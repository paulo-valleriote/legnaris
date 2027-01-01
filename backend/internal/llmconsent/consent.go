package llmconsent

import (
	"context"
	"errors"
	"fmt"
	"time"

	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/user"
	"legnaris/backend/shared/apperr"
)

const (
	Version           = "5"
	generationVersion = "4"
)

const (
	MsgConsentRequired     = "llm consent is required"
	MsgVersionRequired     = "llm consent version is required"
	MsgVersionMismatch     = "llm consent version is not the current one"
	MsgPlanUpgradeRequired = "AI generation requires a paid plan"
)

var ErrUserNotFound = errors.New("user not found")

type Record struct {
	At       *time.Time
	Version  string
	Deleting bool
}

type ConsentStore interface {
	Fetch(ctx context.Context, userID string) (Record, error)
	Grant(ctx context.Context, userID, version string, at time.Time) error
	Clear(ctx context.Context, userID string) error
}

const (
	ReservationDaily = "daily"
)

type PlanSource interface {
	PlanOf(ctx context.Context, userID string) (plan.Plan, error)
}

type OpenGeneration struct {
	ID              string
	UserID          string
	ReservationKind string
	DayUTC          string
}

type GenerationStore interface {
	ListOpenByUserID(ctx context.Context, userID string) ([]OpenGeneration, error)
	DeleteByUserID(ctx context.Context, userID string) (int64, error)
}

type QuotaRefunder interface {
	RefundOpen(ctx context.Context, open OpenGeneration) error
}

type LevelUpRemover interface {
	RemoveByUserID(ctx context.Context, userID string) error
}

type Transactor interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type Service interface {
	Grant(ctx context.Context, userID, version string) error
	Revoke(ctx context.Context, userID string) error
	Gate(ctx context.Context, userID string) error
	GateLevelUp(ctx context.Context, userID string) error
	Status(ctx context.Context, userID string) (Record, error)
}

func CheckConsent(record Record) error {
	if record.At == nil || (record.Version != Version && record.Version != generationVersion) {
		return apperr.NewError(apperr.CodeLLMConsentRequired, MsgConsentRequired, nil)
	}
	return nil
}

func CheckLevelUpConsent(record Record) error {
	if record.At == nil || record.Version != Version {
		return apperr.NewError(apperr.CodeLLMConsentRequired, MsgConsentRequired, nil)
	}
	return nil
}

type service struct {
	consents    ConsentStore
	plans       PlanSource
	generations GenerationStore
	refunder    QuotaRefunder
	levelUps    LevelUpRemover
	tx          Transactor
	now         func() time.Time
}

func NewService(consents ConsentStore, plans PlanSource, generations GenerationStore, refunder QuotaRefunder, levelUps LevelUpRemover, tx Transactor, now func() time.Time) Service {
	return &service{consents: consents, plans: plans, generations: generations, refunder: refunder, levelUps: levelUps, tx: tx, now: now}
}

func (s *service) Grant(ctx context.Context, userID, version string) error {
	if version == "" {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgVersionRequired, nil)
	}
	current, err := s.plans.PlanOf(ctx, userID)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return apperr.NewError(apperr.CodeNotFound, "user not found", err)
		}
		return fmt.Errorf("resolve plan: %w", err)
	}
	if current.ID != plan.IDPaid {
		return apperr.NewError(apperr.CodePlanUpgradeRequired, MsgPlanUpgradeRequired, nil)
	}
	if version != Version {
		return apperr.NewError(apperr.CodeValidation, MsgVersionMismatch, nil)
	}

	if err := s.consents.Grant(ctx, userID, version, s.now()); err != nil {
		return translateUserErr(err)
	}
	return nil
}

func (s *service) Revoke(ctx context.Context, userID string) error {
	err := s.tx.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := s.consents.Clear(txCtx, userID); err != nil {
			return err
		}
		if err := s.refundOpen(txCtx, userID); err != nil {
			return err
		}
		if _, err := s.generations.DeleteByUserID(txCtx, userID); err != nil {
			return err
		}
		return s.levelUps.RemoveByUserID(txCtx, userID)
	})
	if err != nil {
		return fmt.Errorf("revoke llm consent: %w", err)
	}
	err = s.tx.WithTransaction(ctx, func(txCtx context.Context) error {
		return s.levelUps.RemoveByUserID(txCtx, userID)
	})
	if err != nil {
		return fmt.Errorf("remove level ups created during the revoke: %w", err)
	}
	return nil
}

func (s *service) refundOpen(ctx context.Context, userID string) error {
	open, err := s.generations.ListOpenByUserID(ctx, userID)
	if err != nil {
		return err
	}
	for _, generation := range open {
		if err := s.refunder.RefundOpen(ctx, generation); err != nil {
			return fmt.Errorf("refund generation %s: %w", generation.ID, err)
		}
	}
	return nil
}

func (s *service) Gate(ctx context.Context, userID string) error {
	return gate(ctx, s.consents, userID)
}

func (s *service) GateLevelUp(ctx context.Context, userID string) error {
	return gateLevelUp(ctx, s.consents, userID)
}

func gateLevelUp(ctx context.Context, consents ConsentStore, userID string) error {
	user.ForgetAccount(ctx, userID)
	record, err := consents.Fetch(ctx, userID)
	if err != nil {
		return translateUserErr(err)
	}
	if record.Deleting {
		return translateUserErr(ErrUserNotFound)
	}
	return CheckLevelUpConsent(record)
}

type StoreGate struct {
	consents ConsentStore
}

func NewStoreGate(consents ConsentStore) StoreGate {
	return StoreGate{consents: consents}
}

func (g StoreGate) Gate(ctx context.Context, userID string) error {
	return gate(ctx, g.consents, userID)
}

func (g StoreGate) GateLevelUp(ctx context.Context, userID string) error {
	return gateLevelUp(ctx, g.consents, userID)
}

func gate(ctx context.Context, consents ConsentStore, userID string) error {
	record, err := consents.Fetch(ctx, userID)
	if err != nil {
		return translateUserErr(err)
	}
	return CheckConsent(record)
}

func (s *service) Status(ctx context.Context, userID string) (Record, error) {
	record, err := s.consents.Fetch(ctx, userID)
	if err != nil {
		return Record{}, translateUserErr(err)
	}
	return record, nil
}

func translateUserErr(err error) error {
	if errors.Is(err, ErrUserNotFound) {
		return apperr.NewError(apperr.CodeNotFound, "user not found", err)
	}
	return fmt.Errorf("llm consent: %w", err)
}
