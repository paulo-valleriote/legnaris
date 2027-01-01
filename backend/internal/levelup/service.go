package levelup

import (
	"context"
	"errors"

	"legnaris/backend/internal/sheet"
	"legnaris/backend/shared/apperr"
)

const (
	MsgUnsupported = "level up is not supported for this sheet"
	MsgInvalidPlan = "level up choices are not valid"
)

type Sheets interface {
	FetchByID(ctx context.Context, id, ownerID string) (*sheet.Sheet, error)
	Preview(ctx context.Context, cmd sheet.PartialUpdateSheetCommand) (map[string]any, error)
}

type Command struct {
	SheetID string
	OwnerID string
	Picks   Picks
}

type Simulation struct {
	Plan    Plan           `json:"plan"`
	Derived map[string]any `json:"derived"`
}

type Service struct {
	sheets Sheets
}

func NewService(sheets Sheets) *Service {
	return &Service{sheets: sheets}
}

func (s *Service) Plan(ctx context.Context, cmd Command) (Plan, error) {
	stored, err := s.sheets.FetchByID(ctx, cmd.SheetID, cmd.OwnerID)
	if err != nil {
		return Plan{}, err
	}
	return PlanSheet(stored, cmd.Picks)
}

func PlanSheet(stored *sheet.Sheet, picks Picks) (Plan, error) {
	plan, err := For(stored.TemplateID, stored.Data, picks)
	if err != nil {
		return Plan{}, translate(err)
	}
	return plan, nil
}

func (s *Service) Validate(ctx context.Context, cmd Command) (Plan, error) {
	plan, err := s.Plan(ctx, cmd)
	if err != nil {
		return Plan{}, err
	}
	if err := plan.Complete(); err != nil {
		return Plan{}, translate(err)
	}
	if _, err := s.preview(ctx, cmd, plan); err != nil {
		return Plan{}, err
	}
	return plan, nil
}

func (s *Service) Simulate(ctx context.Context, cmd Command) (Simulation, error) {
	plan, err := s.Plan(ctx, cmd)
	if err != nil {
		return Simulation{}, err
	}
	derived, err := s.preview(ctx, cmd, plan)
	if err != nil {
		return Simulation{}, err
	}
	return Simulation{Plan: plan, Derived: derived}, nil
}

func (s *Service) preview(ctx context.Context, cmd Command, plan Plan) (map[string]any, error) {
	return s.sheets.Preview(ctx, sheet.PartialUpdateSheetCommand{
		SheetID: cmd.SheetID, OwnerID: cmd.OwnerID, Data: plan.Changes,
	})
}

func translate(err error) error {
	message := MsgInvalidPlan
	for _, unsupported := range []error{ErrUnsupportedSheet, ErrInvalidLevel, ErrMaxLevel, ErrMulticlass, ErrUnknownClass} {
		if errors.Is(err, unsupported) {
			message = MsgUnsupported
		}
	}
	return apperr.NewError(apperr.CodeInvalidRequest, message, err)
}
