package sheet

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"legnaris/backend/internal/events"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet/sheeterr"
	"legnaris/backend/internal/sheet/template"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/idgen"
	"legnaris/backend/shared/logger"
	"legnaris/backend/shared/maputils"
)

type CreateSheetCommand struct {
	TemplateID string `json:"template_id"`
	Kind       string `json:"kind"`
	SheetName  string `json:"sheet_name"`
	CampaignID string `json:"campaign_id"`
	OwnerID    string `json:"-"`
}

type sheetRef struct {
	id      string
	ownerID string
}

func (r sheetRef) validate() error {
	if err := requireOwner(r.ownerID); err != nil {
		return err
	}
	return requireSheetID(r.id)
}

type PartialUpdateSheetCommand struct {
	SheetID   string         `json:"-"`
	OwnerID   string         `json:"-"`
	RequestID string         `json:"-"`
	Data      map[string]any `json:"data"`
	Dice      *Dice          `json:"dice"`
}

func (c PartialUpdateSheetCommand) ref() sheetRef {
	return sheetRef{id: c.SheetID, ownerID: c.OwnerID}
}

func (c PartialUpdateSheetCommand) hasDelta() bool {
	return len(c.Data) > 0
}

type SetLayoutCommand struct {
	SheetID string  `json:"-"`
	OwnerID string  `json:"-"`
	Layout  *Layout `json:"layout"`
}

type ResetActionCommand struct {
	SheetID   string `json:"-"`
	OwnerID   string `json:"-"`
	ActionID  string `json:"-"`
	RequestID string `json:"request_id"`
}

func (c ResetActionCommand) ref() sheetRef {
	return sheetRef{id: c.SheetID, ownerID: c.OwnerID}
}

type PreviewTemplateCommand struct {
	TemplateID string         `json:"-"`
	Data       map[string]any `json:"data"`
}

type DeleteSheetCommand struct {
	SheetID string `json:"-"`
	OwnerID string `json:"-"`
}

type Service interface {
	Create(ctx context.Context, cmd CreateSheetCommand) (*Sheet, error)
	FetchMySheet(ctx context.Context, ownerID string) (*Sheet, error)
	ListMine(ctx context.Context, ownerID string, kind plan.SheetKind) ([]OwnedSheet, error)
	FetchByID(ctx context.Context, id string, ownerID string) (*Sheet, error)
	Export(ctx context.Context, ownerID, sheetID string) (ExportDocument, error)
	Import(ctx context.Context, cmd ImportCommand) (*Sheet, error)
	CreateWithValues(ctx context.Context, cmd CreateWithValuesCommand, afterInsert AfterInsertHook) (*Sheet, error)
	PartialUpdate(ctx context.Context, cmd PartialUpdateSheetCommand) (map[string]any, error)
	Reset(ctx context.Context, cmd ResetActionCommand) (map[string]any, error)
	Preview(ctx context.Context, cmd PartialUpdateSheetCommand) (map[string]any, error)
	PreviewTemplate(ctx context.Context, cmd PreviewTemplateCommand) (map[string]any, error)
	SetLayout(ctx context.Context, cmd SetLayoutCommand) (*Layout, error)
	Delete(ctx context.Context, cmd DeleteSheetCommand) error
	Duplicate(ctx context.Context, cmd DuplicateSheetCommand) (*Sheet, error)
	CheckSheetLimit(ctx context.Context, ownerID string, kind plan.SheetKind) (LimitStatus, error)
	PlanUsage(ctx context.Context, ownerID string) (PlanUsage, error)
}

const (
	MsgSheetIDNotProvided = "sheet id not provided"
	MsgCampaignIDInvalid  = "campaign_id must be a canonical UUID v7"
	MsgSheetKindInvalid   = "kind must be character, npc or enemy"
	MsgSheetIDInvalid     = "sheet id must be a canonical UUID v7"
	MsgFieldDoesNotExist  = "field does not exist: "
	MsgNestedTooDeep      = "sheet data is nested too deeply"
	MsgOwnerNotProvided   = "authenticated user is required"
	MsgSheetLimitReached  = "sheet limit reached for this kind"
	MsgSheetConflict      = "sheet was changed by another request, try again"
	MsgNothingToUpdate    = "sheet update carries neither data nor dice"
	MsgRequestIDMissing   = "request id not provided"
	MsgRequestIDInvalid   = "request id must be a canonical UUID"
)

const conflictRetryAfter = time.Second

func requireSheetID(id string) error {
	if id == "" {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgSheetIDNotProvided, nil)
	}
	if err := idgen.Validate(id); err != nil {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgSheetIDInvalid, err)
	}
	return nil
}

func requireOwner(ownerID string) error {
	if ownerID == "" {
		return apperr.NewError(apperr.CodeUnauthorized, MsgOwnerNotProvided, nil)
	}
	return nil
}

func requireRequestID(requestID string) error {
	if requestID == "" {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgRequestIDMissing, nil)
	}
	if err := idgen.ValidateRequestID(requestID); err != nil {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgRequestIDInvalid, err)
	}
	return nil
}

func checkOwnership(stored *Sheet, ownerID string) error {
	if stored.OwnerID == "" || stored.OwnerID != ownerID {
		return translateRepoErr("fetch", sheeterr.ErrSheetNotFound)
	}
	return nil
}

type DAGProvider interface {
	DAG(id string) (*template.DAG, bool)
}

type ServiceImpl struct {
	repository      Repository
	templateService template.Service
	provider        DAGProvider
	plans           PlanSource
	tx              TransactionRunner
	linkCleaner     LinkCleaner
	log             logger.StructuredLogger
	publisher       events.Publisher
	draftsAllowed   bool
	campaignScope   CampaignScope
}

func NewService(repository Repository, templateService template.Service, provider DAGProvider, log logger.StructuredLogger, publisher events.Publisher, opts ...ServiceOption) Service {
	if publisher == nil {
		publisher = events.NoOp{}
	}
	svc := &ServiceImpl{
		repository:      repository,
		templateService: templateService,
		provider:        provider,
		log:             log,
		publisher:       publisher,
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc
}

func (s *ServiceImpl) Create(ctx context.Context, cmd CreateSheetCommand) (*Sheet, error) {
	if cmd.OwnerID == "" {
		return nil, apperr.NewError(apperr.CodeUnauthorized, MsgOwnerNotProvided, nil)
	}
	if cmd.CampaignID != "" {
		if err := idgen.Validate(cmd.CampaignID); err != nil {
			return nil, apperr.NewError(apperr.CodeInvalidRequest, MsgCampaignIDInvalid, err)
		}
	}

	kind, err := requireKind(cmd.Kind)
	if err != nil {
		return nil, err
	}

	name, err := ValidateSheetName(cmd.SheetName)
	if err != nil {
		return nil, err
	}

	base, err := s.resolveNewSheet(ctx, cmd.OwnerID, kind, cmd.TemplateID, cmd.CampaignID, (*template.Template).Creatable, true)
	if err != nil {
		return nil, err
	}
	initialData, err := s.seedInitialData(base)
	if err != nil {
		return nil, err
	}
	name, err = nameForSheet(base.tmpl, initialData, name)
	if err != nil {
		return nil, err
	}
	limit := base.limit

	sheetID, err := idgen.New()
	if err != nil {
		return nil, apperr.NewError(apperr.CodeInternal, "failed to generate sheet id", err)
	}

	newSheet := Sheet{
		ID:         sheetID,
		TemplateID: base.tmpl.ID,
		OwnerID:    cmd.OwnerID,
		Kind:       kind,
		Name:       name,
		Data:       initialData,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	err = s.tx.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := s.repository.ReserveSlot(txCtx, cmd.OwnerID, kind, limit); err != nil {
			return err
		}
		return s.repository.Create(txCtx, &newSheet)
	})
	if err != nil {
		return nil, translateCreateErr(err, kind, limit)
	}
	s.publishSheetEvent(eventSheetCreated, cmd.OwnerID, sheetID, newSheet.Version, map[string]any{detailTemplateIDKey: base.tmpl.ID})
	return &newSheet, nil
}

func translateCreateErr(err error, kind plan.SheetKind, limit int) error {
	if errors.Is(err, sheeterr.ErrSheetLimitReached) {
		return sheetLimitError(kind, limit, err)
	}
	return translateRepoErr("create", err)
}

func (s *ServiceImpl) ListMine(ctx context.Context, ownerID string, kind plan.SheetKind) ([]OwnedSheet, error) {
	if err := requireOwner(ownerID); err != nil {
		return nil, err
	}

	found, err := s.repository.ListByOwnerKind(ctx, ownerID, kind)
	if err != nil {
		return nil, translateRepoErr("list", err)
	}

	var owned []OwnedSheet
	templates := make(map[string]*template.Template, len(found))
	for i := range found {
		templateID := found[i].TemplateID
		tmpl, resolved := templates[templateID]
		if !resolved {
			tmpl = s.summaryTemplate(ctx, templateID)
			templates[templateID] = tmpl
		}
		owned = append(owned, OwnedSheet{Sheet: found[i], Summary: summaryOf(tmpl, found[i].Data)})
	}
	return owned, nil
}

func (s *ServiceImpl) summaryTemplate(ctx context.Context, templateID string) *template.Template {
	tmpl, err := s.templateService.FetchTemplate(ctx, &template.FetchTemplateByIDCommand{ID: templateID})
	if err != nil {
		if !errors.Is(err, template.ErrTemplateNotFound) {
			s.log.Warn(ctx, "sheet summary template lookup failed",
				logger.Attribute{Key: detailTemplateIDKey, Value: templateID},
				logger.Attribute{Key: "error", Value: err.Error()},
			)
		}
		return nil
	}
	return tmpl
}

func summaryOf(tmpl *template.Template, data map[string]any) string {
	if tmpl == nil {
		return ""
	}
	return Summary(tmpl, data)
}

func (s *ServiceImpl) FetchMySheet(ctx context.Context, ownerID string) (*Sheet, error) {
	if err := requireOwner(ownerID); err != nil {
		return nil, err
	}

	sheet, err := s.repository.FetchByOwnerID(ctx, ownerID)
	if err != nil {
		return nil, translateRepoErr("fetch", err)
	}

	return sheet, nil
}

func (s *ServiceImpl) FetchByID(ctx context.Context, id string, ownerID string) (*Sheet, error) {
	if err := requireOwner(ownerID); err != nil {
		return nil, err
	}
	if err := requireSheetID(id); err != nil {
		return nil, err
	}

	sheet, err := s.repository.FetchByID(ctx, id)
	if err != nil {
		return nil, translateRepoErr("fetch", err)
	}

	if err := checkOwnership(sheet, ownerID); err != nil {
		return nil, err
	}

	return sheet, nil
}

type preparedSave struct {
	templateID      string
	version         int64
	delta           map[string]any
	merged          map[string]any
	cascade         map[string]any
	name            string
	hitPointCurrent *float64
}

func (s *ServiceImpl) recalculate(ctx context.Context, ref sheetRef, data map[string]any) (*preparedSave, error) {
	storedSheet, err := s.fetchOwned(ctx, ref)
	if err != nil {
		return nil, err
	}

	dag, exists := s.provider.DAG(storedSheet.TemplateID)
	if !exists {
		return nil, apperr.NewError(apperr.CodeNotFound, "DAG not found for template", nil)
	}

	updates, err := maputils.FlattenPathKeys(data)
	if err != nil {
		return nil, translateMapErr("update", err)
	}

	if err := validateSubmittedRanges(dag, updates); err != nil {
		return nil, err
	}
	calculation, err := dag.CalculateSave(storedSheet.Data, updates)
	if err != nil {
		return nil, translateDAGErr(err)
	}
	preservedCurrent, preserved := preserveFifthHitPoints(storedSheet.TemplateID, storedSheet.Data, calculation.Merged, updates)
	var hitPointCurrent *float64
	if storedCurrent, _, ok := fifthHitPointValues(storedSheet.TemplateID, storedSheet.Data); preserved && (!ok || storedCurrent != preservedCurrent || fifthHitPointTypedDiffers(storedSheet.TemplateID, updates, preservedCurrent)) {
		hitPointCurrent = &preservedCurrent
	}

	return &preparedSave{
		templateID:      storedSheet.TemplateID,
		version:         storedSheet.Version,
		delta:           recordAwareDelta(calculation.Normalized, calculation.RecordUpdates),
		merged:          calculation.Merged,
		cascade:         calculation.Cascade,
		name:            sheetNameFromData(dag, calculation.Merged, storedSheet.Name),
		hitPointCurrent: hitPointCurrent,
	}, nil
}

func sheetNameFromData(dag *template.DAG, data map[string]any, fallback string) string {
	if name := dag.NameFrom(data); name != "" && name != fallback {
		return name
	}
	return ""
}

func nameForSheet(tmpl *template.Template, data map[string]any, fallback string) (string, error) {
	name := tmpl.SuggestName(data)
	if name == "" {
		if tmpl.NameLeaf == "" {
			return fallback, nil
		}
		name = fallback
	}
	if err := validateSheetNameLength(tmpl, name); err != nil {
		return "", err
	}
	if err := setSheetNameLeaf(tmpl, data, name); err != nil {
		return "", err
	}
	return name, nil
}

func validateSheetNameLength(tmpl *template.Template, name string) error {
	maxLength := tmpl.NameMaxLength()
	if maxLength > 0 && utf8.RuneCountInString(name) > maxLength {
		return apperr.NewError(apperr.CodeSheetNameTooLong, MsgSheetNameTooLong, nil).
			WithDetails(map[string]any{"max_length": maxLength})
	}
	return nil
}

func setSheetNameLeaf(tmpl *template.Template, data map[string]any, name string) error {
	if err := template.Path(strings.Split(tmpl.NameLeaf, ".")).Set(data, name); err != nil {
		return apperr.NewError(apperr.CodeInternal, "failed to seed sheet name", err)
	}
	return nil
}

func recordAwareDelta(static map[string]any, records []template.RecordUpdate) map[string]any {
	delta := make(map[string]any, len(static)+len(records))
	for key, value := range static {
		delta[key] = value
	}
	for _, update := range records {
		path := template.RecordRowKey(update.ListPath, update.RecordID)
		if update.Remove {
			delta[path] = nil
			continue
		}
		for field, value := range update.Fields {
			delta[template.RecordFieldPath(update.ListPath, update.RecordID, field)] = value
		}
	}
	return delta
}

func (s *ServiceImpl) fetchOwned(ctx context.Context, ref sheetRef) (*Sheet, error) {
	if err := ref.validate(); err != nil {
		return nil, err
	}

	storedSheet, err := s.repository.FetchByID(ctx, ref.id)
	if err != nil {
		return nil, translateRepoErr("fetch", err)
	}
	if err := checkOwnership(storedSheet, ref.ownerID); err != nil {
		return nil, err
	}
	return storedSheet, nil
}

func (s *ServiceImpl) PartialUpdate(ctx context.Context, cmd PartialUpdateSheetCommand) (map[string]any, error) {
	result, err := s.prepareSave(ctx, cmd)
	if err != nil {
		return nil, err
	}

	dbUpdates := map[string]any{"updated_at": time.Now()}
	if cmd.hasDelta() && result.name != "" {
		dbUpdates["name"] = result.name
	}
	if cmd.hasDelta() {
		dbUpdates["data"] = result.merged
	}
	if cmd.Dice != nil {
		block, err := s.validatedDice(ctx, result.templateID, cmd.Dice)
		if err != nil {
			return nil, err
		}
		dbUpdates[diceField] = block
	}

	newVersion, err := s.repository.PartialUpdate(ctx, cmd.SheetID, cmd.OwnerID, result.version, dbUpdates)
	if err == nil {
		s.log.Info(ctx, "sheet patched", append(
			patchLogFields(cmd.SheetID, cmd.RequestID, result.templateID, result.version, result.delta, result.cascade),
			logger.Attribute{Key: "dice_replaced", Value: strconv.FormatBool(cmd.Dice != nil)},
			logger.Attribute{Key: "version_after", Value: strconv.FormatInt(newVersion, 10)},
		)...)
		s.publishSheetUpdated(cmd.OwnerID, cmd.SheetID, changedKeysOf(cmd), newVersion)
		return savedEffects(result)
	}
	if !errors.Is(err, sheeterr.ErrVersionConflict) {
		return nil, translateRepoErr("update", err)
	}
	s.log.Warn(ctx, "sheet patch version conflict",
		patchLogFields(cmd.SheetID, cmd.RequestID, result.templateID, result.version, result.delta, result.cascade)...)
	return nil, apperr.NewError(apperr.CodeConflict, MsgSheetConflict, sheeterr.ErrVersionConflict).
		WithRetryAfter(conflictRetryAfter)
}

func (s *ServiceImpl) Reset(ctx context.Context, cmd ResetActionCommand) (map[string]any, error) {
	if err := cmd.ref().validate(); err != nil {
		return nil, err
	}

	storedSheet, err := s.fetchOwned(ctx, cmd.ref())
	if err != nil {
		return nil, err
	}

	dag, exists := s.provider.DAG(storedSheet.TemplateID)
	if !exists {
		return nil, apperr.NewError(apperr.CodeNotFound, "DAG not found for template", nil)
	}
	if !dag.HasResetAction(cmd.ActionID) {
		return nil, translateDAGErr(template.ErrUnknownResetAction(cmd.ActionID))
	}
	if err := requireRequestID(cmd.RequestID); err != nil {
		return nil, err
	}
	if storedSheet.LastResetRequestID == cmd.RequestID {
		return replayResetEffects(dag, cmd.ActionID, storedSheet.Data)
	}

	calculation, err := dag.CalculateReset(cmd.ActionID, storedSheet.Data)
	if err != nil {
		return nil, translateDAGErr(err)
	}
	effects, err := resetEffects(calculation)
	if err != nil {
		return nil, err
	}

	dbUpdates := map[string]any{
		"updated_at":            time.Now(),
		"data":                  calculation.Merged,
		lastResetRequestIDField: cmd.RequestID,
	}
	newVersion, err := s.repository.PartialUpdate(ctx, cmd.SheetID, cmd.OwnerID, storedSheet.Version, dbUpdates)
	if err != nil {
		if !errors.Is(err, sheeterr.ErrVersionConflict) {
			return nil, translateRepoErr("update", err)
		}
		return nil, apperr.NewError(apperr.CodeConflict, MsgSheetConflict, sheeterr.ErrVersionConflict).
			WithRetryAfter(conflictRetryAfter)
	}

	s.log.Info(ctx, "sheet reset",
		logger.Attribute{Key: sheetIDLogKey, Value: cmd.SheetID},
		logger.Attribute{Key: "template_id", Value: storedSheet.TemplateID},
		logger.Attribute{Key: "request_id", Value: cmd.RequestID},
		logger.Attribute{Key: "action_id", Value: cmd.ActionID},
		logger.Attribute{Key: "version_before", Value: strconv.FormatInt(storedSheet.Version, 10)},
		logger.Attribute{Key: "version_after", Value: strconv.FormatInt(newVersion, 10)},
		logger.Attribute{Key: "changed_paths", Value: strings.Join(calculation.ChangedKeys, ",")},
	)
	s.publishSheetUpdated(cmd.OwnerID, cmd.SheetID, calculation.ChangedKeys, newVersion)
	return effects, nil
}

func resetEffects(calculation template.ResetCalculation) (map[string]any, error) {
	effects := make(map[string]any)
	assigned := recordAwareDelta(calculation.Normalized, calculation.RecordUpdates)
	if err := maputils.ApplyUpdates(effects, assigned); err != nil {
		return nil, translateMapErr("update", err)
	}
	if err := maputils.ApplyUpdates(effects, calculation.Cascade); err != nil {
		return nil, translateMapErr("update", err)
	}
	return effects, nil
}

func replayResetEffects(dag *template.DAG, actionID string, data map[string]any) (map[string]any, error) {
	flat, err := dag.ResetReplayEffects(actionID, data)
	if err != nil {
		return nil, translateDAGErr(err)
	}
	effects := make(map[string]any)
	if err := maputils.ApplyUpdates(effects, flat); err != nil {
		return nil, translateMapErr("update", err)
	}
	return effects, nil
}

func (s *ServiceImpl) prepareSave(ctx context.Context, cmd PartialUpdateSheetCommand) (*preparedSave, error) {
	if cmd.hasDelta() {
		return s.recalculate(ctx, cmd.ref(), cmd.Data)
	}
	if err := cmd.ref().validate(); err != nil {
		return nil, err
	}
	if cmd.Dice == nil {
		return nil, apperr.NewError(apperr.CodeInvalidRequest, MsgNothingToUpdate, nil)
	}
	storedSheet, err := s.fetchOwned(ctx, cmd.ref())
	if err != nil {
		return nil, err
	}
	return &preparedSave{
		templateID: storedSheet.TemplateID,
		version:    storedSheet.Version,
		delta:      map[string]any{},
		cascade:    map[string]any{},
	}, nil
}

func patchLogFields(sheetID, requestID, templateID string, versionBefore int64, delta, cascade map[string]any) []logger.Attribute {
	return []logger.Attribute{
		{Key: sheetIDLogKey, Value: sheetID},
		{Key: "template_id", Value: templateID},
		{Key: "request_id", Value: requestID},
		{Key: "version_before", Value: strconv.FormatInt(versionBefore, 10)},
		{Key: "delta_paths", Value: joinSortedPaths(delta)},
		{Key: "delta_values", Value: numericValuesOf(delta)},
		{Key: "cascade_paths", Value: joinSortedPaths(cascade)},
		{Key: "cascade_values", Value: numericValuesOf(cascade)},
	}
}

func joinSortedPaths(flat map[string]any) string {
	paths := make([]string, 0, len(flat))
	for path := range flat {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return strings.Join(paths, ",")
}

func numericValuesOf(flat map[string]any) string {
	pairs := make([]string, 0, len(flat))
	for path, value := range flat {
		if text, ok := numericText(value); ok {
			pairs = append(pairs, path+"="+text)
		}
	}
	sort.Strings(pairs)
	return strings.Join(pairs, ",")
}

func numericText(value any) (string, bool) {
	switch v := value.(type) {
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case int:
		return strconv.Itoa(v), true
	}
	return "", false
}

func (s *ServiceImpl) Preview(ctx context.Context, cmd PartialUpdateSheetCommand) (map[string]any, error) {
	result, err := s.recalculate(ctx, cmd.ref(), cmd.Data)
	if err != nil {
		return nil, err
	}
	return savedEffects(result)
}

func savedEffects(result *preparedSave) (map[string]any, error) {
	effects, err := nestedCascadingEffects(result.cascade)
	if err != nil {
		return nil, err
	}
	if result.hitPointCurrent != nil {
		if path := fifthHitPointCurrentPath(result.templateID); path != nil {
			if err := maputils.Set(effects, path, *result.hitPointCurrent); err != nil {
				return nil, translateMapErr("update", err)
			}
		}
	}
	return effects, nil
}

func (s *ServiceImpl) PreviewTemplate(ctx context.Context, cmd PreviewTemplateCommand) (map[string]any, error) {
	tmpl, err := s.templateService.FetchCatalogTemplate(ctx, &template.FetchTemplateByIDCommand{ID: cmd.TemplateID})
	if err != nil {
		return nil, translateTemplateErr(err)
	}

	dag, exists := s.provider.DAG(cmd.TemplateID)
	if !exists {
		return nil, apperr.NewError(apperr.CodeNotFound, "template not found", nil)
	}

	seeded := buildNestedAllFields(tmpl.Fields)

	flatSeed, err := maputils.FlattenPathKeys(buildNestedDAGFields(tmpl.Fields))
	if err != nil {
		return nil, translateMapErr("create", err)
	}

	derivedEffects, err := dag.Recalculate(map[string]any{}, flatSeed)
	if err != nil {
		return nil, translateDAGErr(err)
	}
	if err := maputils.ApplyUpdates(seeded, derivedEffects); err != nil {
		return nil, translateMapErr("create", err)
	}

	updates, err := maputils.FlattenPathKeys(cmd.Data)
	if err != nil {
		return nil, translateMapErr("update", err)
	}

	if err := validateSubmittedRanges(dag, updates); err != nil {
		return nil, err
	}
	calculation, err := dag.CalculateSave(seeded, updates)
	if err != nil {
		return nil, translateDAGErr(err)
	}

	return nestedCascadingEffects(calculation.Cascade)
}

func (s *ServiceImpl) SetLayout(ctx context.Context, cmd SetLayoutCommand) (*Layout, error) {
	if err := requireOwner(cmd.OwnerID); err != nil {
		return nil, err
	}
	if err := requireSheetID(cmd.SheetID); err != nil {
		return nil, err
	}

	stored, err := s.repository.FetchByID(ctx, cmd.SheetID)
	if err != nil {
		return nil, translateRepoErr("fetch", err)
	}
	if err := checkOwnership(stored, cmd.OwnerID); err != nil {
		return nil, err
	}

	var layout *Layout
	if !cmd.Layout.IsEmpty() {
		tmpl, err := s.templateService.FetchTemplate(ctx, &template.FetchTemplateByIDCommand{ID: stored.TemplateID})
		if err != nil {
			return nil, translateTemplateErr(err)
		}
		if err := template.ValidateLayout(*tmpl, cmd.Layout.SectionOrder, cmd.Layout.Pinned); err != nil {
			return nil, translateLayoutErr(err)
		}
		layout = cmd.Layout.Clone()
	}

	if err := s.repository.UpdateLayout(ctx, cmd.SheetID, cmd.OwnerID, layout); err != nil {
		return nil, translateRepoErr("update", err)
	}
	s.publishSheetUpdated(cmd.OwnerID, cmd.SheetID, []string{layoutChangedKey}, stored.Version)
	return layout, nil
}

func (s *ServiceImpl) validatedDice(ctx context.Context, templateID string, dice *Dice) (*Dice, error) {
	if dice.IsEmpty() {
		return nil, nil
	}
	tmpl, err := s.templateService.FetchTemplate(ctx, &template.FetchTemplateByIDCommand{ID: templateID})
	if err != nil {
		return nil, translateTemplateErr(err)
	}
	if err := template.ValidateSheetDice(*tmpl, dice.Section, dice.Row); err != nil {
		return nil, translateDiceErr(err)
	}
	return dice.Clone(), nil
}

func (s *ServiceImpl) Delete(ctx context.Context, cmd DeleteSheetCommand) error {
	if err := requireOwner(cmd.OwnerID); err != nil {
		return err
	}
	if err := requireSheetID(cmd.SheetID); err != nil {
		return err
	}

	stored, err := s.repository.FetchByID(ctx, cmd.SheetID)
	if err != nil {
		return translateRepoErr("delete", err)
	}
	if err := checkOwnership(stored, cmd.OwnerID); err != nil {
		return err
	}

	var removed []RemovedLink
	remove := func(txCtx context.Context) error {
		removed = nil
		if err := s.repository.DeleteByID(txCtx, cmd.SheetID, cmd.OwnerID); err != nil {
			return err
		}
		if s.linkCleaner != nil {
			found, err := s.linkCleaner.DeleteForSheet(txCtx, cmd.SheetID)
			if err != nil {
				return err
			}
			removed = found
		}
		if !s.planLimitsEnabled() {
			return nil
		}
		return s.repository.ReleaseSlot(txCtx, cmd.OwnerID, stored.Kind)
	}

	if s.tx == nil {
		err = remove(ctx)
	} else {
		err = s.tx.WithTransaction(ctx, remove)
	}
	if err != nil {
		return translateRepoErr("delete", err)
	}
	if s.linkCleaner != nil && len(removed) > 0 {
		s.linkCleaner.PublishSheetUnlinked(stored.Kind, removed)
	}
	s.publishSheetEvent(eventSheetDeleted, cmd.OwnerID, cmd.SheetID, stored.Version, map[string]any{})
	return nil
}

func translateTemplateErr(err error) error {
	if err == nil {
		return nil
	}
	var appErr *apperr.Error
	if errors.As(err, &appErr) {
		return err
	}
	if errors.Is(err, template.ErrTemplateIDNotProvided) || errors.Is(err, template.ErrTemplateIDInvalid) {
		return apperr.NewError(apperr.CodeInvalidRequest, err.Error(), nil)
	}
	if errors.Is(err, template.ErrTemplateNotFound) {
		return apperr.NewError(apperr.CodeNotFound, "template not found", err)
	}
	return apperr.NewError(apperr.CodeInternal, "failed to fetch template", err)
}

func translateLayoutErr(err error) error {
	if err == nil {
		return nil
	}
	var appErr *apperr.Error
	if errors.As(err, &appErr) {
		return err
	}
	var unknownSection *template.UnknownLayoutSectionError
	var unknownRow *template.UnknownLayoutRowError
	var duplicate *template.DuplicateLayoutKeyError
	if errors.As(err, &unknownSection) || errors.As(err, &unknownRow) || errors.As(err, &duplicate) {
		return apperr.NewError(apperr.CodeInvalidRequest, "invalid layout: "+err.Error(), err)
	}
	return apperr.NewError(apperr.CodeInternal, "failed to validate layout", err)
}

func translateDiceErr(err error) error {
	if err == nil {
		return nil
	}
	var appErr *apperr.Error
	if errors.As(err, &appErr) {
		return err
	}
	var unknownSection *template.UnknownDiceSectionError
	var unknownRow *template.UnknownDiceRowError
	var invalid *template.InvalidDiceError
	var tooMany *template.TooManyDiceOverridesError
	if errors.As(err, &unknownSection) || errors.As(err, &unknownRow) || errors.As(err, &invalid) || errors.As(err, &tooMany) {
		return apperr.NewError(apperr.CodeInvalidRequest, "invalid dice: "+err.Error(), err)
	}
	return apperr.NewError(apperr.CodeInternal, "failed to validate dice", err)
}

func translateRepoErr(op string, err error) error {
	if err == nil {
		return nil
	}
	var appErr *apperr.Error
	if errors.As(err, &appErr) {
		return err
	}
	if errors.Is(err, sheeterr.ErrSheetNotFound) {
		return apperr.NewError(apperr.CodeNotFound, "sheet not found", err)
	}
	return apperr.NewError(apperr.CodeInternal, "failed to "+op+" sheet", err)
}

const errorDetailField = "field"

func translateOutOfRangeErr(err error) error {
	var outOfRange *template.ValueOutOfRangeError
	if !errors.As(err, &outOfRange) {
		return nil
	}
	details := map[string]any{errorDetailField: outOfRange.Key}
	if outOfRange.Min != nil {
		details["min"] = *outOfRange.Min
	}
	if outOfRange.Max != nil {
		details["max"] = *outOfRange.Max
	}
	return apperr.NewError(apperr.CodeInvalidRequest, outOfRange.Error(), err).WithDetails(details)
}

func translateValueTypeErr(err error) error {
	var notWhole *template.ValueNotWholeError
	if errors.As(err, &notWhole) {
		return apperr.NewError(apperr.CodeInvalidRequest, notWhole.Error(), err).
			WithDetails(map[string]any{errorDetailField: notWhole.Key})
	}
	var notAllowed *template.ValueNotAllowedError
	if errors.As(err, &notAllowed) {
		return apperr.NewError(apperr.CodeInvalidRequest, notAllowed.Error(), err).
			WithDetails(map[string]any{errorDetailField: notAllowed.Key, "allowed": notAllowed.Allowed})
	}
	return nil
}

func translateTemplateTypedErr(err error) error {
	var unknownField *template.UnknownFieldError
	if errors.As(err, &unknownField) {
		return apperr.NewError(apperr.CodeUnknownField, MsgFieldDoesNotExist+unknownField.Key, nil)
	}
	var notEditable *template.NotEditableError
	if errors.As(err, &notEditable) {
		return apperr.NewError(apperr.CodeInvalidRequest, notEditable.Error(), nil)
	}
	if rangeErr := translateOutOfRangeErr(err); rangeErr != nil {
		return rangeErr
	}
	if valueErr := translateValueTypeErr(err); valueErr != nil {
		return valueErr
	}
	if nestedErr := translateNestedErr(err); nestedErr != nil {
		return nestedErr
	}
	var tooLong *template.TextTooLongError
	if errors.As(err, &tooLong) {
		return apperr.NewError(apperr.CodeInvalidRequest, tooLong.Error(), err)
	}
	var wrongType *template.FieldTypeError
	if errors.As(err, &wrongType) {
		return apperr.NewError(apperr.CodeInvalidRequest, wrongType.Error(), err)
	}
	var invalidFlag *template.FlagValueError
	if errors.As(err, &invalidFlag) {
		return apperr.NewError(apperr.CodeInvalidRequest, invalidFlag.Error(), err)
	}
	var conflict *template.ExclusiveGroupConflictError
	if errors.As(err, &conflict) {
		return apperr.NewError(
			apperr.CodeInvalidRequest,
			"conflicting exclusive options: "+conflict.Group,
			err,
		)
	}
	var invalidExclusive *template.ExclusiveValueTypeError
	if errors.As(err, &invalidExclusive) {
		return apperr.NewError(
			apperr.CodeInvalidRequest,
			"exclusive option must be numeric: "+invalidExclusive.Key,
			err,
		)
	}
	return nil
}

func translateDAGErr(err error) error {
	if err == nil {
		return nil
	}
	var appErr *apperr.Error
	if errors.As(err, &appErr) {
		return err
	}
	if typed := translateTemplateTypedErr(err); typed != nil {
		return typed
	}
	if errors.Is(err, maputils.ErrMaxDepthExceeded) {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgNestedTooDeep, err)
	}
	switch {
	case isMaputilsDataErr(err):
		return apperr.NewError(apperr.CodeInvalidRequest, "invalid sheet data", err)
	case errors.Is(err, template.ErrFormulaEval):
		return apperr.NewError(apperr.CodeInvalidRequest, err.Error(), nil)
	case errors.Is(err, template.ErrNilOriginalData), errors.Is(err, template.ErrNilUpdatedData):
		return apperr.NewError(apperr.CodeInvalidRequest, err.Error(), nil)
	case errors.Is(err, template.ErrInfiniteCycle):
		return apperr.NewError(apperr.CodeCycleDetected, err.Error(), nil)
	}
	return apperr.NewError(apperr.CodeInternal, "dag recalculation failed", err)
}

func translateNestedErr(err error) error {
	var unknownReset *template.UnknownResetActionError
	if errors.As(err, &unknownReset) {
		return apperr.NewError(apperr.CodeNotFound, unknownReset.Error(), err)
	}
	var invalidReset *template.InvalidResetActionError
	if errors.As(err, &invalidReset) {
		return apperr.NewError(apperr.CodeInvalidRequest, invalidReset.Error(), err)
	}

	var unknownRecordField *template.UnknownRecordFieldError
	if errors.As(err, &unknownRecordField) {
		return apperr.NewError(
			apperr.CodeUnknownField,
			MsgFieldDoesNotExist+unknownRecordField.ListPath+"."+unknownRecordField.Field,
			nil,
		)
	}
	var invalidRecordID *template.RecordIDError
	var invalidRecordValue *template.InvalidRecordValueError
	var recordPosition *template.RecordPositionError
	var capacityExceeded *template.ListCapacityExceededError
	if errors.As(err, &invalidRecordID) || errors.As(err, &invalidRecordValue) ||
		errors.As(err, &recordPosition) || errors.As(err, &capacityExceeded) {
		return apperr.NewError(apperr.CodeInvalidRequest, err.Error(), err)
	}
	return nil
}

func translateMapErr(op string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, maputils.ErrMaxDepthExceeded) {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgNestedTooDeep, err)
	}
	if isMaputilsDataErr(err) {
		return apperr.NewError(apperr.CodeInvalidRequest, "invalid sheet data", err)
	}
	return apperr.NewError(apperr.CodeInternal, "failed to "+op+" sheet", err)
}

func isMaputilsDataErr(err error) bool {
	return errors.Is(err, maputils.ErrEmptyPath) ||
		errors.Is(err, maputils.ErrNilMap) ||
		errors.Is(err, maputils.ErrNotMap)
}

func nestedCascadingEffects(flat map[string]any) (map[string]any, error) {
	nested := make(map[string]any)
	if err := maputils.ApplyUpdates(nested, flat); err != nil {
		return nil, translateMapErr("update", err)
	}
	return nested, nil
}

func buildNestedAllFields(group template.FieldGroup) map[string]any {
	return buildNestedFields(group, true)
}

func buildNestedDAGFields(group template.FieldGroup) map[string]any {
	return buildNestedFields(group, false)
}

func buildNestedFields(group template.FieldGroup, includeLists bool) map[string]any {
	result := make(map[string]any)
	for name, node := range group {
		switch {
		case node.IsLeaf():
			result[name] = node.Schema.SeedValue()
		case node.IsGroup():
			nested := buildNestedFields(node.Children, includeLists)
			if len(nested) > 0 {
				result[name] = nested
			}
		case node.IsList() && includeLists:
			result[name] = map[string]any{}
		}
	}
	return result
}
