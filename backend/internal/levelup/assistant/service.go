package assistant

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/levelup"
	"legnaris/backend/internal/plan"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/idgen"
	"legnaris/backend/shared/logger"
)

const (
	MaxRequestRunes = 500

	MsgDisabled            = "level up assistant is not available"
	MsgPlanUpgradeRequired = "the level up assistant requires a paid plan"
	MsgInvalidLocale       = "locale must be en or pt-BR"
	MsgRequestTooLong      = "request must be at most 500 characters"
	MsgQuotaExceeded       = "daily level up limit reached"
	MsgCapReached          = "level up assistant is at capacity today"
	MsgInProgress          = "a level up is already in progress"
	MsgUnavailable         = "level up assistant failed"

	countersRetention = 48 * time.Hour
)

var locales = map[string]bool{"en": true, "pt-BR": true}

type Store interface {
	HasOpen(ctx context.Context, userID string) (bool, error)
	Insert(ctx context.Context, job Job) error
	ReserveDaily(ctx context.Context, userID, dayUTC string, expiresAt time.Time) (Refusal, error)
	ReserveCap(ctx context.Context, dayUTC string, limit int, expiresAt time.Time) (used int, ok bool, err error)
	RemoveByUserID(ctx context.Context, userID string) error
	FindOwned(ctx context.Context, userID, id string) (Job, error)
	DailyUsage(ctx context.Context, userID, dayUTC string) (Usage, error)
}

type ConsentGate interface {
	GateLevelUp(ctx context.Context, userID string) error
}

type Config struct {
	Enabled  bool
	DailyCap int
}

type Deps struct {
	Store     Store
	Sheets    levelup.Sheets
	Plans     generation.PlanSource
	Consent   ConsentGate
	Tx        generation.Transactor
	Publisher generation.Publisher
	Observer  CapObserver
	Logger    logger.StructuredLogger
}

type CapObserver interface {
	LevelUpCapUsage(used, limit int)
}

type CreateCommand struct {
	UserID  string
	SheetID string
	Locale  string
	Request string
}

type Created struct {
	JobID string
	Plan  *levelup.Plan
}

type Service struct {
	cfg   Config
	deps  Deps
	rules *levelup.Service
	now   func() time.Time
}

func NewService(cfg Config, deps Deps, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{cfg: cfg, deps: deps, rules: levelup.NewService(deps.Sheets), now: now}
}

func (s *Service) Create(ctx context.Context, cmd CreateCommand) (Created, error) {
	if !s.cfg.Enabled {
		return Created{}, apperr.NewError(apperr.CodeProviderUnavailable, MsgDisabled, nil)
	}
	if !locales[cmd.Locale] {
		return Created{}, apperr.NewError(apperr.CodeInvalidRequest, MsgInvalidLocale, nil)
	}
	request := strings.Join(strings.Fields(generation.SanitizeConcept(cmd.Request)), " ")
	if utf8.RuneCountInString(request) > MaxRequestRunes {
		return Created{}, apperr.NewError(apperr.CodeInvalidRequest, MsgRequestTooLong, nil)
	}
	if err := s.requirePaid(ctx, cmd.UserID); err != nil {
		return Created{}, err
	}
	stored, err := s.deps.Sheets.FetchByID(ctx, cmd.SheetID, cmd.UserID)
	if err != nil {
		return Created{}, err
	}
	planned, err := levelup.PlanSheet(stored, nil)
	if err != nil {
		return Created{}, err
	}
	if len(planned.Choices) == 0 {
		return Created{Plan: &planned}, nil
	}
	if err := s.deps.Consent.GateLevelUp(ctx, cmd.UserID); err != nil {
		return Created{}, err
	}
	open, err := s.deps.Store.HasOpen(ctx, cmd.UserID)
	if err != nil {
		return Created{}, apperr.NewError(apperr.CodeInternal, MsgUnavailable, err)
	}
	if open {
		return Created{}, apperr.NewError(apperr.CodeGenerationInProgress, MsgInProgress, ErrActiveExists)
	}

	id, err := idgen.New()
	if err != nil {
		return Created{}, apperr.NewError(apperr.CodeInternal, MsgUnavailable, fmt.Errorf("generate id: %w", err))
	}
	now := s.now().UTC()
	job := Job{
		ID:           id,
		UserID:       cmd.UserID,
		SheetID:      stored.ID,
		SheetVersion: int(stored.Version),
		Locale:       cmd.Locale,
		Request:      request,
		Status:       StatusQueued,
		Step:         StepQueued,
		ActiveUserID: cmd.UserID,
		DayUTC:       now.Format(time.DateOnly),
		CreatedAt:    now,
		ExpiresAt:    now.Add(Retention),
	}
	if err := s.reserveAndInsert(ctx, job); err != nil {
		return Created{}, s.preferOpenJob(ctx, cmd.UserID, err)
	}
	if err := s.confirmConsent(ctx, cmd.UserID); err != nil {
		return Created{}, err
	}
	s.publish(ctx, id)
	return Created{JobID: id}, nil
}

func (s *Service) publish(ctx context.Context, id string) {
	if s.deps.Publisher == nil {
		return
	}
	if err := s.deps.Publisher.Publish(ctx, generation.Message{ID: id}); err != nil && s.deps.Logger != nil {
		s.deps.Logger.Warn(ctx, "level up publish failed; the sweeper will republish",
			logger.Attribute{Key: attrJobID, Value: id},
			logger.Attribute{Key: attrError, Value: err.Error()})
	}
}

func (s *Service) Preview(ctx context.Context, cmd levelup.Command) (levelup.Simulation, error) {
	if !s.cfg.Enabled {
		return levelup.Simulation{}, apperr.NewError(apperr.CodeProviderUnavailable, MsgDisabled, nil)
	}
	if err := s.requirePaid(ctx, cmd.OwnerID); err != nil {
		return levelup.Simulation{}, err
	}
	return s.rules.Simulate(ctx, cmd)
}

func (s *Service) requirePaid(ctx context.Context, userID string) error {
	current, err := s.deps.Plans.PlanOf(ctx, userID)
	if err != nil {
		return apperr.NewError(apperr.CodeInternal, MsgUnavailable, fmt.Errorf("resolve plan: %w", err))
	}
	if current.ID != plan.IDPaid {
		return apperr.NewError(apperr.CodePlanUpgradeRequired, MsgPlanUpgradeRequired, nil)
	}
	return nil
}

func (s *Service) reserveAndInsert(ctx context.Context, job Job) error {
	y, m, d := job.CreatedAt.Date()
	dayStart := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	expiresAt := dayStart.Add(countersRetention)
	retryAfter := dayStart.Add(24 * time.Hour).Sub(job.CreatedAt)

	used, capRefused := 0, false
	err := s.deps.Tx.WithTransaction(ctx, func(txCtx context.Context) error {
		reserved, ok, err := s.deps.Store.ReserveCap(txCtx, job.DayUTC, s.cfg.DailyCap, expiresAt)
		if err != nil {
			return fmt.Errorf("reserve level up cap: %w", err)
		}
		used, capRefused = reserved, !ok
		if !ok {
			return apperr.NewError(apperr.CodeGenerationCapReached, MsgCapReached, nil).WithRetryAfter(retryAfter)
		}
		refusal, err := s.deps.Store.ReserveDaily(txCtx, job.UserID, job.DayUTC, expiresAt)
		if err != nil {
			return err
		}
		if refusal != Allowed {
			return apperr.NewError(apperr.CodeQuotaExceeded, MsgQuotaExceeded, nil).WithRetryAfter(retryAfter)
		}
		return s.deps.Store.Insert(txCtx, job)
	})
	if s.deps.Observer != nil && (err == nil || capRefused) {
		s.deps.Observer.LevelUpCapUsage(used, s.cfg.DailyCap)
	}
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrActiveExists) {
		return apperr.NewError(apperr.CodeGenerationInProgress, MsgInProgress, err)
	}
	var appErr *apperr.Error
	if errors.As(err, &appErr) {
		return appErr
	}
	return apperr.NewError(apperr.CodeInternal, MsgUnavailable, err)
}

func (s *Service) preferOpenJob(ctx context.Context, userID string, refused error) error {
	var appErr *apperr.Error
	if !errors.As(refused, &appErr) || (appErr.Code != apperr.CodeQuotaExceeded && appErr.Code != apperr.CodeGenerationCapReached) {
		return refused
	}
	if open, err := s.deps.Store.HasOpen(ctx, userID); err != nil || !open {
		return refused
	}
	return apperr.NewError(apperr.CodeGenerationInProgress, MsgInProgress, ErrActiveExists)
}

func (s *Service) confirmConsent(ctx context.Context, userID string) error {
	refused := s.deps.Consent.GateLevelUp(ctx, userID)
	var appErr *apperr.Error
	if !errors.As(refused, &appErr) || (appErr.Code != apperr.CodeLLMConsentRequired && appErr.Code != apperr.CodeNotFound) {
		return nil
	}
	err := s.deps.Tx.WithTransaction(ctx, func(txCtx context.Context) error {
		return s.deps.Store.RemoveByUserID(txCtx, userID)
	})
	if err != nil {
		return apperr.NewError(apperr.CodeInternal, MsgUnavailable, err)
	}
	return appErr
}
