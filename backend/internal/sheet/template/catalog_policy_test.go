package template

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"legnaris/backend/internal/engine"
	"legnaris/backend/internal/license"
	"legnaris/backend/internal/sheet/catalog"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/unicode/norm"
)

var shippedTemplateIDPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*_v[1-9][0-9]*$`)

var l10nKeyPattern = regexp.MustCompile(`^\s*'([^']+)':`)

var genreCatalogDenylist = []string{
	"Call of Cthulhu",
	"Chaosium",
	"RuneQuest",
	"Pendragon",
	"Fantasy World",
	"Futureworld",
	"Superworld",
	"BRP",
	"Basic Roleplaying",
	"d20 Modern",
	"d20 System",
	"Modern SRD",
	"Cepheus Engine",
	"Samardan Press",
	"Traveller",
	"Mongoose",
	"Far Future Enterprises",
	"WotC",
}

var catalogDenylist = append(append([]string{}, fifthEditionDenylist...), genreCatalogDenylist...)

var catalogScanAllowlist = map[string]string{
	"web/src/l10n/strings.ts:srd.attribution": "required CC-BY-4.0 legal attribution rendered only at /srd",
}

var denylistDisposition = map[string]string{
	"Dungeons & Dragons":     "banned from shipped catalog copy",
	"D&D":                    "banned from shipped catalog copy",
	"D&D Beyond":             "banned from shipped catalog copy",
	"Wizards of the Coast":   "banned from shipped catalog copy; only the legal srd.attribution may name it",
	"Player's Handbook":      "banned from shipped catalog copy",
	"official":               "banned as a whole word from shipped catalog copy",
	"licensed by":            "banned from shipped catalog copy",
	"powered by":             "banned from shipped catalog copy",
	"Forgotten Realms":       "banned from shipped catalog copy",
	"Strahd":                 "banned from shipped catalog copy",
	"Orcus":                  "banned from shipped catalog copy",
	"Tiamat":                 "banned from shipped catalog copy",
	"beholder":               "banned from shipped catalog copy",
	"mind flayer":            "banned from shipped catalog copy",
	"race":                   "banned as a whole word from shipped catalog copy; the product uses species",
	"Call of Cthulhu":        "banned from shipped catalog copy; allowed only in the ORC legal block",
	"Chaosium":               "banned from shipped catalog copy; allowed only in the ORC legal block",
	"RuneQuest":              "banned from shipped catalog copy; allowed only in the ORC legal block",
	"Pendragon":              "banned from shipped catalog copy; allowed only in the ORC legal block",
	"Fantasy World":          "banned from shipped catalog copy; allowed only in the ORC legal block",
	"Futureworld":            "banned from shipped catalog copy; allowed only in the ORC legal block",
	"Superworld":             "banned from shipped catalog copy; allowed only in the ORC legal block",
	"BRP":                    "banned from shipped catalog copy; allowed only in the ORC legal block",
	"Basic Roleplaying":      "banned from shipped catalog copy; allowed only in the ORC legal block",
	"d20 Modern":             "banned from shipped catalog copy; reserved for the OGL legal block",
	"d20 System":             "banned from shipped catalog copy; reserved for the OGL legal block",
	"Modern SRD":             "banned from shipped catalog copy; reserved for the OGL legal block",
	"Cepheus Engine":         "banned from shipped catalog copy; the app will not cite the mark",
	"Samardan Press":         "banned from shipped catalog copy; the app will not cite the mark",
	"Traveller":              "banned from shipped catalog copy; its IP is not used",
	"Mongoose":               "banned from shipped catalog copy; its IP is not used",
	"Far Future Enterprises": "banned from shipped catalog copy; its IP is not used",
	"WotC":                   "banned from shipped catalog copy; reserved for the OGL legal block",
}

type catalogText struct {
	field string
	text  string
}

func TestShippedTemplateIDsFollowTheVersionedPolicy(t *testing.T) {
	seen := make(map[string]struct{}, len(defaultTemplates))
	for _, tmpl := range defaultTemplates {
		t.Run("Happy path: "+tmpl.ID, func(t *testing.T) {
			assert.Regexp(t, shippedTemplateIDPattern, tmpl.ID, "a shipped template id must be <slug>_v<N>")
			_, duplicate := seen[tmpl.ID]
			assert.False(t, duplicate, "template id %s is declared twice", tmpl.ID)
			seen[tmpl.ID] = struct{}{}
		})
	}
}

func TestRetiredTemplateStillResolves(t *testing.T) {
	registry, err := BuildRegistry(engine.NewFormulaEngine())
	require.NoError(t, err)
	service := NewService(registry)

	tmpl, err := service.FetchTemplate(context.Background(), &FetchTemplateByIDCommand{ID: fantasyV1Template.ID})
	require.NoError(t, err)
	require.NotNil(t, tmpl)
	assert.Equal(t, StateRetired, tmpl.State)
	assert.True(t, tmpl.Available(true))
	assert.True(t, tmpl.Available(false))
	assert.False(t, tmpl.Creatable(true))
	assert.False(t, tmpl.Creatable(false))
}

func TestCatalogProvenanceCoversEveryShippedTemplate(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "context", "catalog-provenance.md"))
	require.NoError(t, err)
	rows := provenanceRows(string(data))

	for _, tmpl := range defaultTemplates {
		t.Run("Happy path: "+tmpl.ID, func(t *testing.T) {
			rowLicense, ok := rows[tmpl.ID]
			require.True(t, ok, "catalog-provenance.md needs a line for %s", tmpl.ID)
			assert.Equal(t, string(license.Normalize(tmpl.License)), rowLicense, "the provenance license must match the template")
		})
	}

	t.Run("Happy path: the license blocks have their provenance rows", func(t *testing.T) {
		assert.Contains(t, rows, "srd.attribution")
		assert.Contains(t, rows, "srd.adaptation")
		assert.Contains(t, rows, "orc")
	})
}

func provenanceRows(document string) map[string]string {
	rows := make(map[string]string)
	for _, line := range strings.Split(document, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "| `") {
			continue
		}
		parts := strings.Split(trimmed, "|")
		if len(parts) < 3 {
			continue
		}
		id := strings.Trim(strings.TrimSpace(parts[1]), "`")
		rows[id] = strings.TrimSpace(parts[2])
	}
	return rows
}

func TestShippedCatalogUsesNoDeniedTerm(t *testing.T) {
	for _, tmpl := range defaultTemplates {
		t.Run("Happy path: "+tmpl.ID, func(t *testing.T) {
			for _, text := range catalogTextsOfTemplate(tmpl) {
				if term, denied := catalogDenylistScanner.deniedTermIn(text.text); denied {
					t.Errorf("%s field %s contains the denied term %q", tmpl.ID, text.field, term)
				}
			}
		})
	}

	for _, system := range defaultGameSystemList {
		t.Run("Happy path: game system "+system.ID, func(t *testing.T) {
			for _, text := range catalogTextsOfGameSystem(system) {
				if term, denied := catalogDenylistScanner.deniedTermIn(text.text); denied {
					t.Errorf("game system %s field %s contains the denied term %q", system.ID, text.field, term)
				}
			}
		})
	}
}

func TestShippedFixturesUseNoDeniedTerm(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "sheettest", "*.go"))
	require.NoError(t, err)
	require.NotEmpty(t, files)

	for _, file := range files {
		data, err := os.ReadFile(file)
		require.NoError(t, err)
		if term, denied := catalogDenylistScanner.deniedTermIn(string(data)); denied {
			t.Errorf("sheettest fixture %s contains the denied term %q", file, term)
		}
	}
}

func TestWebL10nUsesNoDeniedTermOutsideTheAllowlist(t *testing.T) {
	path := filepath.Join("..", "..", "..", "..", "web", "src", "l10n", "strings.ts")
	data, err := os.ReadFile(path)
	require.NoError(t, err)

	currentKey := ""
	for lineNumber, line := range strings.Split(string(data), "\n") {
		if match := l10nKeyPattern.FindStringSubmatch(line); match != nil {
			currentKey = match[1]
		}
		if _, allowed := catalogScanAllowlist["web/src/l10n/strings.ts:"+currentKey]; allowed {
			continue
		}
		if term, denied := catalogDenylistScanner.deniedTermIn(line); denied {
			t.Errorf("web/src/l10n/strings.ts:%d key %s contains the denied term %q", lineNumber+1, currentKey, term)
		}
	}
}

func TestContentCatalogDenylist(t *testing.T) {
	data := catalog.MustLoad()
	for _, class := range data.Classes {
		values := []string{class.Name, class.ToolProficiencies, class.WeaponTrainingNote}
		for _, option := range class.StartingEquipment {
			values = append(values, option.Text)
		}
		for _, resource := range class.Resources {
			values = append(values, resource.Name)
		}
		for _, level := range class.Levels {
			values = append(values, level.Features...)
		}
		for _, value := range values {
			if term, denied := catalogDenylistScanner.deniedTermIn(value); denied {
				t.Errorf("content catalog class %q contains the denied term %q", class.ID, term)
			}
		}
	}

	subclasses := catalog.MustLoadSubclasses()
	for _, subclass := range subclasses.Subclasses {
		values := []string{subclass.Name}
		for _, feature := range subclass.Features {
			values = append(values, feature.Name)
		}
		values = append(values, subclass.SpellOptions...)
		for _, spell := range subclass.PreparedSpells {
			values = append(values, spell.Name)
		}
		for _, value := range values {
			if term, denied := catalogDenylistScanner.deniedTermIn(value); denied {
				t.Errorf("content catalog subclass %q contains the denied term %q", subclass.ID, term)
			}
		}
	}

	species := catalog.MustLoadSpecies()
	for _, entry := range species.Species {
		values := []string{entry.Name}
		for _, trait := range entry.Traits {
			values = append(values, trait.Name)
		}
		for _, option := range entry.Options {
			values = append(values, option.Name, option.DamageType, option.Giant)
		}
		for _, spell := range entry.Spells {
			values = append(values, spell.Name)
		}
		for _, value := range values {
			if term, denied := catalogDenylistScanner.deniedTermIn(value); denied {
				t.Errorf("content catalog species %q contains the denied term %q", entry.ID, term)
			}
		}
	}
	for _, lineage := range species.Lineages {
		values := []string{lineage.Name, lineage.DamageResistance}
		for _, trait := range lineage.Traits {
			values = append(values, trait.Name)
		}
		for _, spell := range lineage.Spells {
			values = append(values, spell.Name, spell.Source, spell.AbilitySource)
		}
		if lineage.Device != nil {
			values = append(values, lineage.Device.Name, lineage.Device.Spell)
		}
		for _, value := range values {
			if term, denied := catalogDenylistScanner.deniedTermIn(value); denied {
				t.Errorf("content catalog lineage %q contains the denied term %q", lineage.ID, term)
			}
		}
	}

	backgrounds := catalog.MustLoadBackgrounds()
	for _, background := range backgrounds.Backgrounds {
		values := []string{background.Name, background.FeatID, background.FeatOption, background.ToolProficiency.Name, background.ToolProficiency.Category}
		for _, option := range background.Equipment {
			values = append(values, option.Text)
		}
		for _, value := range values {
			if term, denied := catalogDenylistScanner.deniedTermIn(value); denied {
				t.Errorf("content catalog background %q contains the denied term %q", background.ID, term)
			}
		}
	}

	feats := catalog.MustLoadFeats()
	for _, feat := range feats.Feats {
		values := []string{feat.Name, feat.Category}
		for _, prerequisite := range feat.Prerequisites {
			values = append(values, prerequisite.Feature)
			values = append(values, prerequisite.Abilities...)
		}
		values = append(values, feat.AbilityChoices...)
		if feat.Mechanics != nil {
			values = append(values, feat.Mechanics.SpellListChoices...)
			values = append(values, feat.Mechanics.SpellcastingAbilityChoices...)
			values = append(values, feat.Mechanics.FreeCast, feat.Mechanics.SpellChange, feat.Mechanics.WeaponDamageRollTwiceChooseOne)
			values = append(values, feat.Mechanics.ProficiencyFrom...)
			values = append(values, feat.Mechanics.AttackType, feat.Mechanics.Grip, feat.Mechanics.WeaponProperty, feat.Mechanics.PeerlessAimRecharge, feat.Mechanics.CriticalExtraDamage)
			values = append(values, feat.Mechanics.ArmorTypes...)
			values = append(values, feat.Mechanics.WeaponProperties...)
			values = append(values, feat.Mechanics.IgnoreResistance...)
		}
		for _, value := range values {
			if term, denied := catalogDenylistScanner.deniedTermIn(value); denied {
				t.Errorf("content catalog feat %q contains the denied term %q", feat.ID, term)
			}
		}
	}

	invocations := catalog.MustLoadInvocations()
	for _, invocation := range invocations.Invocations {
		values := []string{invocation.Name}
		for _, prerequisite := range invocation.Prerequisites {
			values = append(values, prerequisite.Type, prerequisite.Value)
		}
		if invocation.Mechanics != nil {
			values = append(values, invocation.Mechanics.Spell, invocation.Mechanics.CastWithoutSlot,
				invocation.Mechanics.DamageBonus, invocation.Mechanics.DamageType, invocation.Mechanics.NameCapacity,
				invocation.Mechanics.Condition, invocation.Mechanics.MaxTargetSize)
			values = append(values, invocation.Mechanics.DamageTypeChoices...)
			values = append(values, invocation.Mechanics.FamiliarSpecialForms...)
			values = append(values, invocation.Mechanics.FamiliarSpeeds...)
			values = append(values, invocation.Mechanics.FamiliarDamageTypeChoices...)
		}
		for _, value := range values {
			if term, denied := catalogDenylistScanner.deniedTermIn(value); denied {
				t.Errorf("content catalog invocation %q contains the denied term %q", invocation.ID, term)
			}
		}
	}

	spells := catalog.MustLoadSpells()
	for _, spell := range spells.Spells {
		values := []string{spell.Name, spell.School, spell.CastingTime, spell.Range.Type, spell.Duration}
		values = append(values, spell.Components...)
		for _, class := range spell.Classes {
			values = append(values, class.ID)
		}
		for _, value := range values {
			if term, denied := catalogDenylistScanner.deniedTermIn(value); denied {
				t.Errorf("content catalog spell %q contains the denied term %q", spell.ID, term)
			}
		}
	}

	equipment := catalog.MustLoadEquipment()
	for _, weapon := range equipment.Weapons {
		values := []string{weapon.Name, weapon.Category, weapon.Kind, weapon.Damage, weapon.DamageType, weapon.Mastery}
		for _, property := range weapon.Properties {
			values = append(values, property.ID, property.Ammunition, property.VersatileDamage, property.Exception)
		}
		for _, value := range values {
			if term, denied := catalogDenylistScanner.deniedTermIn(value); denied {
				t.Errorf("content catalog weapon %q contains the denied term %q", weapon.ID, term)
			}
		}
	}
	for _, armor := range equipment.Armors {
		values := []string{armor.Name, armor.Category, armor.DonAction}
		for _, value := range values {
			if term, denied := catalogDenylistScanner.deniedTermIn(value); denied {
				t.Errorf("content catalog armor %q contains the denied term %q", armor.ID, term)
			}
		}
	}
	for _, item := range equipment.Gear {
		values := []string{item.Name, item.Category, item.WeightNote}
		values = append(values, item.Contents...)
		for _, variant := range item.Variants {
			values = append(values, variant.Name, variant.Unit, variant.Storage)
		}
		for _, value := range values {
			if term, denied := catalogDenylistScanner.deniedTermIn(value); denied {
				t.Errorf("content catalog gear %q contains the denied term %q", item.ID, term)
			}
		}
	}
	for _, tool := range equipment.Tools {
		values := []string{tool.Name, tool.Category, tool.Ability}
		for _, variant := range tool.Variants {
			values = append(values, variant.Name)
		}
		for _, value := range values {
			if term, denied := catalogDenylistScanner.deniedTermIn(value); denied {
				t.Errorf("content catalog tool %q contains the denied term %q", tool.ID, term)
			}
		}
	}
	for _, tag := range catalog.TagVocabulary() {
		values := []string{tag.ID, tag.Name, tag.Axis}
		for _, value := range values {
			if term, denied := catalogDenylistScanner.deniedTermIn(value); denied {
				t.Errorf("content catalog tag %q contains the denied term %q", tag.ID, term)
			}
		}
	}

	metamagic := catalog.MustLoadMetamagic()
	for _, option := range metamagic.Metamagic {
		values := []string{option.Name}
		if option.Mechanics != nil {
			values = append(values, option.Mechanics.ProtectCreatures, option.Mechanics.RerollDamageDice, option.Mechanics.CastingTime)
			values = append(values, option.Mechanics.DamageTypes...)
		}
		for _, value := range values {
			if term, denied := catalogDenylistScanner.deniedTermIn(value); denied {
				t.Errorf("content catalog metamagic %q contains the denied term %q", option.ID, term)
			}
		}
	}
}

func TestDenylistTermsHaveAnExplicitDisposition(t *testing.T) {
	for _, term := range catalogDenylist {
		t.Run("Happy path: "+term, func(t *testing.T) {
			disposition, ok := denylistDisposition[term]
			assert.True(t, ok, "denylist term %q needs a disposition", term)
			assert.NotEmpty(t, disposition)
		})
	}

	assert.Len(t, denylistDisposition, len(catalogDenylist), "the disposition map must not carry extra terms")
}

func TestDeniedTermScanner(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		wantTerm string
	}{
		{name: "Error: a trademark is found", text: "A Dungeons & Dragons table", wantTerm: "Dungeons & Dragons"},
		{name: "Edge: a punctuation token is found case-insensitively", text: "the d&d rules", wantTerm: "D&D"},
		{name: "Edge: an accented name is found", text: "\u00d3rcus waits", wantTerm: "Orcus"},
		{name: "Edge: a whole word is matched inside a sentence", text: "an official ruling", wantTerm: "official"},
		{name: "Happy path: a longer word is not a whole-word match", text: "officially unofficial", wantTerm: ""},
		{name: "Happy path: a plural is not a whole-word match", text: "beholders and races", wantTerm: ""},
		{name: "Happy path: clean catalog copy passes", text: "5E compatible: Fighter, Elf, Acolyte", wantTerm: ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			term, denied := catalogDenylistScanner.deniedTermIn(tc.text)
			if tc.wantTerm == "" {
				assert.False(t, denied)
				return
			}
			assert.True(t, denied)
			assert.Equal(t, tc.wantTerm, term)
		})
	}
}

func catalogTextsOfTemplate(tmpl Template) []catalogText {
	texts := []catalogText{
		{field: "id", text: tmpl.ID},
		{field: "name", text: tmpl.Name},
		{field: "prompt_guidance", text: tmpl.PromptGuidance},
	}
	for kind, guidance := range tmpl.PromptGuidanceByKind {
		texts = append(texts, catalogText{field: "prompt_guidance_by_kind." + string(kind), text: guidance})
	}
	for _, action := range tmpl.Actions {
		texts = append(texts, catalogText{field: "actions." + action.ID + ".id", text: action.ID})
		texts = append(texts, catalogText{field: "actions." + action.ID + ".label", text: action.Label})
	}
	texts = append(texts, catalogTextsOfGroup("fields", tmpl.Fields)...)
	return texts
}

func catalogTextsOfGroup(prefix string, group FieldGroup) []catalogText {
	texts := make([]catalogText, 0)
	for key, node := range group {
		field := prefix + "." + key
		texts = append(texts, catalogText{field: field, text: key})
		texts = append(texts, catalogText{field: field + ".label", text: node.Label})
		for i, column := range node.Columns {
			texts = append(texts, catalogText{field: field + ".columns[" + strconv.Itoa(i) + "]", text: column})
		}
		if node.Schema != nil {
			texts = append(texts, catalogText{field: field + ".schema.label", text: node.Schema.Label})
			texts = append(texts, catalogText{field: field + ".schema.option_label", text: node.Schema.OptionLabel})
			texts = append(texts, catalogText{field: field + ".schema.column_label", text: node.Schema.ColumnLabel})
			for i, value := range node.Schema.GenerationEnum {
				texts = append(texts, catalogText{field: field + ".schema.generation_enum[" + strconv.Itoa(i) + "]", text: value})
			}
		}
		if node.List != nil {
			texts = append(texts, catalogText{field: field + ".list.label", text: node.List.Label})
			for i, column := range node.List.Columns {
				texts = append(texts, catalogText{field: field + ".list.columns[" + strconv.Itoa(i) + "]", text: column})
			}
			texts = append(texts, catalogTextsOfGroup(field+".list.shape", node.List.Shape)...)
		}
		texts = append(texts, catalogTextsOfGroup(field, node.Children)...)
	}
	return texts
}

func catalogTextsOfGameSystem(system GameSystem) []catalogText {
	texts := []catalogText{
		{field: "id", text: system.ID},
		{field: "name", text: system.Name},
		{field: "compatibility_label", text: system.CompatibilityLabel},
		{field: "notice.label", text: system.Notice.Label},
		{field: "notice.path", text: system.Notice.Path},
		{field: "brief", text: system.Brief},
	}
	groups := map[string][]string{
		"allowed_names.classes":     system.AllowedNames.Classes,
		"allowed_names.subclasses":  system.AllowedNames.Subclasses,
		"allowed_names.species":     system.AllowedNames.Species,
		"allowed_names.backgrounds": system.AllowedNames.Backgrounds,
		"allowed_names.conditions":  system.AllowedNames.Conditions,
	}
	for field, names := range groups {
		for i, name := range names {
			texts = append(texts, catalogText{field: field + "[" + strconv.Itoa(i) + "]", text: name})
		}
	}
	return texts
}

type denylistScanner struct {
	terms    []string
	patterns []*regexp.Regexp
}

func compileDenylist(terms []string) *denylistScanner {
	scanner := &denylistScanner{}
	for _, term := range terms {
		folded := foldForDenylist(term)
		if folded == "" {
			continue
		}
		scanner.terms = append(scanner.terms, term)
		scanner.patterns = append(scanner.patterns, wholeWordPattern(folded))
	}
	return scanner
}

func (scanner *denylistScanner) deniedTermIn(text string) (string, bool) {
	if text == "" {
		return "", false
	}
	folded := foldForDenylist(text)
	for i, pattern := range scanner.patterns {
		if pattern.MatchString(folded) {
			return scanner.terms[i], true
		}
	}
	return "", false
}

var catalogDenylistScanner = compileDenylist(catalogDenylist)

func wholeWordPattern(needle string) *regexp.Regexp {
	return regexp.MustCompile(`(?:^|[^\p{L}\p{N}])` + regexp.QuoteMeta(needle) + `(?:$|[^\p{L}\p{N}])`)
}

func foldForDenylist(value string) string {
	var builder strings.Builder
	for _, r := range norm.NFD.String(strings.ToLower(value)) {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		builder.WriteRune(r)
	}
	return builder.String()
}

func TestBuildRegistryRejectsUnknownLicense(t *testing.T) {
	tmpl := fantasyV1Template
	tmpl.ID = "unknown_license_v1"
	tmpl.License = "ogl-1.0a"

	_, err := buildRegistry(engine.NewFormulaEngine(), []Template{tmpl})

	require.ErrorIs(t, err, ErrInvalidTemplateLicense)
	assert.Contains(t, err.Error(), "ogl-1.0a")
}

func TestTemplateDTOExposesTheNormalizedLicense(t *testing.T) {
	t.Run("Happy path: an empty license reads as own", func(t *testing.T) {
		tmpl := fantasyV1Template
		tmpl.License = ""

		assert.Equal(t, license.Own, tmpl.ToDTO().License)
	})

	t.Run("Happy path: the fifth templates expose CC-BY-4.0", func(t *testing.T) {
		assert.Equal(t, license.CCBY4, fifthCharacterTemplate.ToDTO().License)
		assert.Equal(t, license.CCBY4, fifthStatBlockTemplate.ToDTO().License)
	})
}

func TestTemplateDTOJSONCarriesTheLicense(t *testing.T) {
	raw, err := json.Marshal(fifthCharacterTemplate.ToDTO())
	require.NoError(t, err)
	assert.Contains(t, string(raw), `"license":"cc-by-4.0"`)
}
