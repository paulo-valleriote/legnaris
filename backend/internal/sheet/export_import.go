package sheet

import (
	"context"
	"fmt"
	"strings"
	"time"

	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/idgen"
	"legnaris/backend/shared/maputils"
)

const defaultExportName = "sheet"

const (
	ExportSchemaVersion = 1

	MsgImportSchemaMissing     = "schema_version is required"
	MsgImportSchemaUnsupported = "schema_version is not supported"
	MsgImportSheetMissing      = "sheet is required"
	MsgImportTemplateMismatch  = "template is not available for import"
	MsgImportKindMismatch      = "kind is not accepted by the template"
	detailSchemaVersionKey     = "schema_version"
	detailSupportedKey         = "supported"
)

type ExportDocument struct {
	SchemaVersion int         `json:"schema_version"`
	ExportedAt    time.Time   `json:"exported_at"`
	Sheet         ExportSheet `json:"sheet"`
}

type ExportSheet struct {
	TemplateID string         `json:"template_id"`
	Kind       string         `json:"kind"`
	Name       string         `json:"name"`
	Data       map[string]any `json:"data"`
	Layout     *Layout        `json:"layout,omitempty"`
	Dice       Dice           `json:"dice"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

type ImportCommand struct {
	OwnerID       string       `json:"-"`
	SchemaVersion *int         `json:"schema_version"`
	ExportedAt    string       `json:"exported_at"`
	Sheet         *ImportSheet `json:"sheet"`
}

type ImportSheet struct {
	TemplateID string         `json:"template_id"`
	Kind       string         `json:"kind"`
	Name       string         `json:"name"`
	Data       map[string]any `json:"data"`
	Layout     *Layout        `json:"layout"`
	Dice       *Dice          `json:"dice"`
	CreatedAt  string         `json:"created_at"`
	UpdatedAt  string         `json:"updated_at"`
}

func (s *ServiceImpl) Export(ctx context.Context, ownerID, sheetID string) (ExportDocument, error) {
	if err := requireOwner(ownerID); err != nil {
		return ExportDocument{}, err
	}
	if err := requireSheetID(sheetID); err != nil {
		return ExportDocument{}, err
	}
	stored, err := s.fetchOwned(ctx, sheetRef{id: sheetID, ownerID: ownerID})
	if err != nil {
		return ExportDocument{}, err
	}
	return ExportDocument{
		SchemaVersion: ExportSchemaVersion,
		ExportedAt:    time.Now().UTC(),
		Sheet: ExportSheet{
			TemplateID: stored.TemplateID,
			Kind:       string(stored.Kind),
			Name:       stored.Name,
			Data:       maputils.DeepCopy(stored.Data),
			Layout:     stored.Layout.Clone(),
			Dice:       stored.Dice.Block(),
			CreatedAt:  stored.CreatedAt,
			UpdatedAt:  stored.UpdatedAt,
		},
	}, nil
}

func (s *ServiceImpl) Import(ctx context.Context, cmd ImportCommand) (*Sheet, error) {
	if err := validateImportEnvelope(cmd); err != nil {
		return nil, err
	}
	kind, tmpl, dag, limit, err := s.resolveImport(ctx, cmd)
	if err != nil {
		return nil, err
	}
	name, data, layout, dice, err := s.prepareImport(tmpl, dag, cmd.Sheet)
	if err != nil {
		return nil, err
	}
	return s.createImported(ctx, cmd.OwnerID, tmpl, kind, limit, name, data, layout, dice)
}

func validateImportEnvelope(cmd ImportCommand) error {
	if cmd.SchemaVersion == nil {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgImportSchemaMissing, nil)
	}
	if *cmd.SchemaVersion != ExportSchemaVersion {
		return apperr.NewError(apperr.CodeSheetImportSchemaUnsupported, MsgImportSchemaUnsupported, nil).
			WithDetails(map[string]any{
				detailSchemaVersionKey: *cmd.SchemaVersion,
				detailSupportedKey:     []int{ExportSchemaVersion},
			})
	}
	if cmd.Sheet == nil {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgImportSheetMissing, nil)
	}
	return nil
}

func (s *ServiceImpl) resolveImport(ctx context.Context, cmd ImportCommand) (plan.SheetKind, *template.Template, *template.DAG, int, error) {
	kind, ok := plan.ParseSheetKind(cmd.Sheet.Kind)
	if !ok {
		return "", nil, nil, 0, importKindMismatch(cmd.Sheet.Kind, cmd.Sheet.TemplateID)
	}
	tmpl, err := s.templateService.FetchTemplate(ctx, &template.FetchTemplateByIDCommand{ID: cmd.Sheet.TemplateID})
	if err != nil || !tmpl.Creatable(s.draftsAllowed) {
		return "", nil, nil, 0, importTemplateMismatch(cmd.Sheet.TemplateID, err)
	}
	if !tmpl.AcceptsKind(kind) {
		return "", nil, nil, 0, importKindMismatch(cmd.Sheet.Kind, cmd.Sheet.TemplateID)
	}
	if !s.planLimitsEnabled() {
		return "", nil, nil, 0, apperr.NewError(apperr.CodeInternal, MsgLimitsNotConfigured, nil)
	}
	current, err := s.plans.PlanOf(ctx, cmd.OwnerID)
	if err != nil {
		return "", nil, nil, 0, apperr.NewError(apperr.CodeInternal, "failed to resolve plan", err)
	}
	dag, exists := s.provider.DAG(tmpl.ID)
	if !exists {
		return "", nil, nil, 0, apperr.NewError(apperr.CodeNotFound, "template not found", nil)
	}
	return kind, tmpl, dag, current.SheetLimit(kind), nil
}

func (s *ServiceImpl) prepareImport(tmpl *template.Template, dag *template.DAG, source *ImportSheet) (string, map[string]any, *Layout, *Dice, error) {
	name, err := ValidateSheetName(source.Name)
	if err != nil {
		return "", nil, nil, nil, err
	}
	if err := validateSheetNameLength(tmpl, name); err != nil {
		return "", nil, nil, nil, err
	}
	seed, err := s.seedInitialData(creationBase{tmpl: tmpl, dag: dag})
	if err != nil {
		return "", nil, nil, nil, err
	}
	data, err := s.applyValues(dag, seed, source.Data)
	if err != nil {
		return "", nil, nil, nil, err
	}
	capFifthHitPointCurrent(tmpl.ID, data)
	if tmpl.NameLeaf != "" {
		if err := setSheetNameLeaf(tmpl, data, name); err != nil {
			return "", nil, nil, nil, err
		}
	}
	var layout *Layout
	if source.Layout != nil && !source.Layout.IsEmpty() {
		if err := template.ValidateLayout(*tmpl, source.Layout.SectionOrder, source.Layout.Pinned); err != nil {
			return "", nil, nil, nil, translateLayoutErr(err)
		}
		layout = source.Layout.Clone()
	}
	var dice *Dice
	if source.Dice != nil && !source.Dice.IsEmpty() {
		if err := template.ValidateSheetDice(*tmpl, source.Dice.Section, source.Dice.Row); err != nil {
			return "", nil, nil, nil, translateDiceErr(err)
		}
		dice = source.Dice.Clone()
	}
	return name, data, layout, dice, nil
}

func (s *ServiceImpl) createImported(ctx context.Context, ownerID string, tmpl *template.Template, kind plan.SheetKind, limit int, name string, data map[string]any, layout *Layout, dice *Dice) (*Sheet, error) {
	sheetID, err := idgen.New()
	if err != nil {
		return nil, apperr.NewError(apperr.CodeInternal, "failed to generate sheet id", err)
	}
	now := time.Now()
	created := Sheet{
		ID:         sheetID,
		TemplateID: tmpl.ID,
		OwnerID:    ownerID,
		Kind:       kind,
		Name:       name,
		Data:       data,
		Layout:     layout,
		Dice:       dice,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	err = s.tx.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := s.repository.ReserveSlot(txCtx, ownerID, kind, limit); err != nil {
			return err
		}
		return s.repository.Create(txCtx, &created)
	})
	if err != nil {
		return nil, translateCreateErr(err, kind, limit)
	}
	s.publishSheetEvent(eventSheetCreated, ownerID, created.ID, created.Version, map[string]any{detailTemplateIDKey: tmpl.ID})
	return &created, nil
}

func importTemplateMismatch(templateID string, cause error) error {
	return apperr.NewError(apperr.CodeTemplateMismatch, MsgImportTemplateMismatch, cause).
		WithDetails(map[string]any{detailTemplateIDKey: templateID})
}

func importKindMismatch(kind, templateID string) error {
	return apperr.NewError(apperr.CodeSheetKindMismatch, MsgImportKindMismatch, nil).
		WithDetails(map[string]any{"kind": kind, detailTemplateIDKey: templateID})
}

func ExportFilename(name string) (string, string) {
	original := strings.TrimSpace(name)
	if original == "" {
		original = defaultExportName
	}
	var ascii strings.Builder
	lastHyphen := false
	for _, r := range strings.ToLower(original) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			ascii.WriteRune(r)
			lastHyphen = false
		case r == '-' || r == '_' || r == ' ':
			if ascii.Len() > 0 && !lastHyphen {
				ascii.WriteByte('-')
				lastHyphen = true
			}
		}
	}
	slug := strings.Trim(ascii.String(), "-")
	if len(slug) > 60 {
		slug = strings.Trim(slug[:60], "-")
	}
	if slug == "" {
		slug = defaultExportName
	}
	return slug, rfc5987Encode(original)
}

func rfc5987Encode(value string) string {
	var b strings.Builder
	for i := 0; i < len(value); i++ {
		c := value[i]
		if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') ||
			strings.ContainsRune("!#$&+-.^_`|~", rune(c)) {
			b.WriteByte(c)
			continue
		}
		fmt.Fprintf(&b, "%%%02X", c)
	}
	return b.String()
}
