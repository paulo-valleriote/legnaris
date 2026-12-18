package generation

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/catalog"
	"legnaris/backend/internal/sheet/template"
	sharedjson "legnaris/backend/shared/json"
)

const (
	ToolLookupCatalog = "lookup_catalog"
	ToolValidateDraft = "validate_draft"

	ToolErrMissingFilter      = "missing_filter"
	ToolErrInvalidTerm        = "invalid_term"
	ToolErrLevelOutOfRange    = "level_out_of_range"
	ToolErrUnknownClass       = "unknown_class"
	ToolErrCatalogUnavailable = "catalog_unavailable"
	ToolErrInvalidArguments   = "invalid_arguments"
	ToolErrInvalidDraft       = "invalid_draft"

	toolMaxTermRunes     = 80
	toolMaxResults       = 10
	toolMaxLevel         = 20
	toolMinLevel         = 1
	toolSubclassLevel    = 3
	toolMaxDraftBytes    = 64 * 1024
	toolMaxViolations    = 50
	toolDraftArgumentKey = "rascunho"
)

type ToolError struct {
	Code    string
	Field   string
	Allowed []string
}

func (e *ToolError) Error() string {
	return "tool error: " + e.Code
}

func toolError(code, field string, allowed ...string) error {
	return &ToolError{Code: code, Field: field, Allowed: allowed}
}

func ToolErrorResult(err error) json.RawMessage {
	var toolErr *ToolError
	if !errors.As(err, &toolErr) {
		toolErr = &ToolError{Code: ToolErrCatalogUnavailable}
	}
	out := map[string]any{"erro": toolErr.Code}
	if toolErr.Field != "" {
		out["campo"] = toolErr.Field
	}
	if len(toolErr.Allowed) > 0 {
		out["permitidos"] = toolErr.Allowed
	}
	raw, _ := json.Marshal(out)
	return raw
}

type lookupArguments struct {
	Termo  string   `json:"termo"`
	Classe string   `json:"classe"`
	Nivel  *float64 `json:"nivel"`
}

type LookupItem struct {
	Nome        string `json:"nome"`
	Tipo        string `json:"tipo"`
	Classe      string `json:"classe"`
	NivelMinimo int    `json:"nivel_minimo"`
}

type LookupResult struct {
	Resultados []LookupItem `json:"resultados"`
	Total      int          `json:"total"`
	Truncado   bool         `json:"truncado"`
}

func LookupCatalogSpec() (llm.ToolSpec, error) {
	data, err := catalog.Load()
	if err != nil {
		return llm.ToolSpec{}, toolError(ToolErrCatalogUnavailable, "")
	}
	classes := catalogClassNames(data)
	parameters, err := json.Marshal(map[string]any{
		schemaType: characterKeyObject,
		characterKeyProperties: map[string]any{
			"termo":  map[string]any{schemaType: "string", "maxLength": toolMaxTermRunes},
			"classe": map[string]any{schemaType: "string", "enum": classes},
			"nivel":  map[string]any{schemaType: "integer", "minimum": toolMinLevel, "maximum": toolMaxLevel},
		},
		characterKeyAdditionalProperties: false,
	})
	if err != nil {
		return llm.ToolSpec{}, err
	}
	return llm.ToolSpec{
		Name:        ToolLookupCatalog,
		Description: "Look up spells, subclasses and feats in the rules catalog by a term, a class name or a character level. With a class and a level, spells are limited to the circles that class can cast at that level; without a class, spells ignore the level, and a level always filters feats and subclasses by their minimum level. Use it before naming an option you are not sure exists.",
		Parameters:  parameters,
	}, nil
}

func checkLookupArguments(args lookupArguments) error {
	term := strings.TrimSpace(args.Termo)
	if term == "" && strings.TrimSpace(args.Classe) == "" {
		return toolError(ToolErrMissingFilter, "")
	}
	if utf8.RuneCountInString(term) > toolMaxTermRunes || containsControl(term) {
		return toolError(ToolErrInvalidTerm, "termo")
	}
	if args.Nivel != nil {
		level := *args.Nivel
		if level != math.Trunc(level) || level < toolMinLevel || level > toolMaxLevel {
			return toolError(ToolErrLevelOutOfRange, "nivel")
		}
	}
	return nil
}

func LookupCatalog(raw json.RawMessage) (json.RawMessage, error) {
	var args lookupArguments
	if err := sharedjson.DecodeBytes(raw, &args); err != nil {
		return nil, toolError(ToolErrInvalidArguments, "")
	}
	if err := checkLookupArguments(args); err != nil {
		return nil, err
	}
	term := strings.TrimSpace(args.Termo)
	data, err := catalog.Load()
	if err != nil {
		return nil, toolError(ToolErrCatalogUnavailable, "")
	}
	class, classFilter, err := resolveLookupClass(data, args.Classe)
	if err != nil {
		return nil, err
	}
	items, err := catalogLookupItems(data, newSelectionText(term).plain, class, classFilter, args.Nivel)
	if err != nil {
		return nil, err
	}
	result := LookupResult{Total: len(items)}
	if len(items) > toolMaxResults {
		items = items[:toolMaxResults]
		result.Truncado = true
	}
	result.Resultados = items
	if result.Resultados == nil {
		result.Resultados = []LookupItem{}
	}
	out, err := json.Marshal(result)
	if err != nil {
		return nil, toolError(ToolErrCatalogUnavailable, "")
	}
	return out, nil
}

type DraftContext struct {
	Selection Selection
	Template  *template.Template
	DAG       *template.DAG
}

func ValidateDraftSpec(selection Selection) (llm.ToolSpec, error) {
	schema, err := CharacterBuildSchema(selection)
	if err != nil {
		return llm.ToolSpec{}, err
	}
	parameters, err := json.Marshal(map[string]any{
		schemaType: characterKeyObject,
		characterKeyProperties: map[string]any{
			toolDraftArgumentKey: json.RawMessage(schema),
		},
		"required":                       []string{toolDraftArgumentKey},
		characterKeyAdditionalProperties: false,
	})
	if err != nil {
		return llm.ToolSpec{}, err
	}
	return llm.ToolSpec{
		Name:        ToolValidateDraft,
		Description: "Check a character draft with the same rules the delivered sheet must pass. Send the draft in the same shape as the final answer.",
		Parameters:  parameters,
	}, nil
}

type DraftViolation struct {
	Campo  string `json:"campo"`
	Motivo string `json:"motivo"`
}

type DraftReport struct {
	Valido    bool             `json:"valido"`
	Violacoes []DraftViolation `json:"violacoes"`
}

func ValidateDraft(ctx DraftContext, raw json.RawMessage) (json.RawMessage, error) {
	var args map[string]json.RawMessage
	if err := sharedjson.DecodeBytes(raw, &args); err != nil {
		return nil, toolError(ToolErrInvalidArguments, "")
	}
	draft, ok := args[toolDraftArgumentKey]
	if !ok {
		return nil, toolError(ToolErrInvalidDraft, toolDraftArgumentKey)
	}
	if len(draft) > toolMaxDraftBytes {
		return nil, toolError(ToolErrInvalidDraft, toolDraftArgumentKey)
	}
	order, err := ParseCharacterBuild(draft)
	if err != nil {
		return nil, toolError(ToolErrInvalidDraft, toolDraftArgumentKey)
	}
	values, _, err := BuildCharacterWithChoicesFill(ctx.Selection, order)
	if err != nil {
		return nil, toolError(ToolErrInvalidDraft, toolDraftArgumentKey)
	}
	assembled, err := AssembleCharacter(ctx.Template, ctx.DAG, plan.KindCharacter, values)
	if err != nil {
		return nil, toolError(ToolErrInvalidDraft, toolDraftArgumentKey)
	}
	report := draftReport(DeliveredViolations(plan.KindCharacter, assembled))
	out, err := json.Marshal(report)
	if err != nil {
		return nil, toolError(ToolErrInvalidDraft, toolDraftArgumentKey)
	}
	return out, nil
}

func draftReport(violations []Violation) DraftReport {
	report := DraftReport{Valido: len(violations) == 0, Violacoes: []DraftViolation{}}
	for i, violation := range violations {
		if i == toolMaxViolations {
			break
		}
		report.Violacoes = append(report.Violacoes, DraftViolation{
			Campo:  strings.TrimSuffix(violation.Field, ":"),
			Motivo: violation.Reason,
		})
	}
	return report
}

func catalogClassNames(data *catalog.Data) []string {
	names := make([]string, 0, len(data.Classes))
	for _, class := range data.Classes {
		names = append(names, class.Name)
	}
	sort.Strings(names)
	return names
}

func resolveLookupClass(data *catalog.Data, name string) (catalog.Class, bool, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return catalog.Class{}, false, nil
	}
	class, ok := findClass(data.Classes, name)
	if !ok {
		return catalog.Class{}, false, toolError(ToolErrUnknownClass, "classe", catalogClassNames(data)...)
	}
	return class, true, nil
}

func catalogLookupItems(data *catalog.Data, term string, class catalog.Class, classFilter bool, level *float64) ([]LookupItem, error) {
	items, err := spellLookupItems(term, class, classFilter, level)
	if err != nil {
		return nil, err
	}
	items = append(items, subclassLookupItems(data, term, class.ID, classFilter, level)...)
	if !classFilter {
		feats, err := feathLookupItems(term, level)
		if err != nil {
			return nil, err
		}
		items = append(items, feats...)
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Tipo != items[j].Tipo {
			return items[i].Tipo < items[j].Tipo
		}
		return items[i].Nome < items[j].Nome
	})
	return items, nil
}

func spellLookupItems(term string, class catalog.Class, classFilter bool, level *float64) ([]LookupItem, error) {
	spells, err := catalog.LoadSpells()
	if err != nil {
		return nil, toolError(ToolErrCatalogUnavailable, "")
	}
	castable := castableSpellNames(class, classFilter, level)
	var items []LookupItem
	for _, spell := range spells.Spells {
		if classFilter && !spellHasClass(spell, class.ID) {
			continue
		}
		if castable != nil && !castable[spell.Name] {
			continue
		}
		if !matchesTerm(spell.Name, term) {
			continue
		}
		items = append(items, LookupItem{Nome: spell.Name, Tipo: "magia", Classe: class.Name, NivelMinimo: spell.Level})
	}
	return items, nil
}

func castableSpellNames(class catalog.Class, classFilter bool, level *float64) map[string]bool {
	if !classFilter || level == nil {
		return nil
	}
	castable := map[string]bool{}
	for _, cantrips := range []bool{false, true} {
		for _, name := range characterSpellsForClass(class, int(*level), cantrips) {
			castable[name] = true
		}
	}
	return castable
}

func subclassLookupItems(data *catalog.Data, term, classID string, classFilter bool, level *float64) []LookupItem {
	if level != nil && *level < toolSubclassLevel {
		return nil
	}
	subclasses, err := catalog.LoadSubclasses()
	if err != nil {
		return nil
	}
	var items []LookupItem
	for _, subclass := range subclasses.Subclasses {
		if classFilter && subclass.ClassID != classID {
			continue
		}
		if !matchesTerm(subclass.Name, term) {
			continue
		}
		items = append(items, LookupItem{Nome: subclass.Name, Tipo: "subclasse", Classe: classNameFor(data, subclass.ClassID), NivelMinimo: toolSubclassLevel})
	}
	return items
}

func feathLookupItems(term string, level *float64) ([]LookupItem, error) {
	feats, err := catalog.LoadFeats()
	if err != nil {
		return nil, toolError(ToolErrCatalogUnavailable, "")
	}
	var items []LookupItem
	for _, feat := range feats.Feats {
		if level != nil && float64(feat.MinimumLevel) > *level {
			continue
		}
		if !matchesTerm(feat.Name, term) {
			continue
		}
		items = append(items, LookupItem{Nome: feat.Name, Tipo: "talento", NivelMinimo: feat.MinimumLevel})
	}
	return items, nil
}

func spellHasClass(spell catalog.Spell, classID string) bool {
	return slices.ContainsFunc(spell.Classes, func(entry catalog.SpellClass) bool {
		return entry.ID == classID
	})
}

func classNameFor(data *catalog.Data, classID string) string {
	for _, class := range data.Classes {
		if class.ID == classID {
			return class.Name
		}
	}
	return ""
}

func matchesTerm(name, term string) bool {
	if term == "" {
		return true
	}
	return strings.Contains(newSelectionText(name).plain, term)
}

func containsControl(value string) bool {
	for _, r := range value {
		if unicode.IsControl(r) {
			return true
		}
	}
	return false
}
