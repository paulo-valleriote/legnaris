package admin

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"legnaris/backend/internal/billing"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/user"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/idgen"
)

const maxReasonRunes = 500

type Option func(*Service)

func WithNow(now func() time.Time) Option {
	return func(s *Service) {
		if now != nil {
			s.now = now
		}
	}
}

func WithIDGenerator(newID func() (string, error)) Option {
	return func(s *Service) {
		if newID != nil {
			s.newID = newID
		}
	}
}

type Service struct {
	accounts      AccountReader
	subscriptions SubscriptionReader
	quotas        QuotaReader
	quotaResetter QuotaResetter
	audit         AuditStore
	tx            Transactor
	now           func() time.Time
	newID         func() (string, error)
}

func NewService(
	accounts AccountReader,
	subscriptions SubscriptionReader,
	quotas QuotaReader,
	quotaResetter QuotaResetter,
	audit AuditStore,
	tx Transactor,
	opts ...Option,
) *Service {
	service := &Service{
		accounts:      accounts,
		subscriptions: subscriptions,
		quotas:        quotas,
		quotaResetter: quotaResetter,
		audit:         audit,
		tx:            tx,
		now:           time.Now,
		newID:         idgen.New,
	}
	for _, opt := range opts {
		opt(service)
	}
	return service
}

func (s *Service) ViewByID(ctx context.Context, userID string) (View, error) {
	if err := idgen.Validate(userID); err != nil {
		return View{}, userNotFound()
	}
	account, err := s.accounts.FetchByID(ctx, userID)
	if err != nil {
		return View{}, accountError(err)
	}
	return s.view(ctx, account)
}

func (s *Service) ViewByEmail(ctx context.Context, email string) (View, error) {
	account, err := s.findByEmail(ctx, email)
	if err != nil {
		return View{}, accountError(err)
	}
	return s.view(ctx, account)
}

func (s *Service) ResetQuota(ctx context.Context, command ResetQuotaCommand) (ResetQuotaResult, error) {
	if err := idgen.Validate(command.TargetUserID); err != nil {
		return ResetQuotaResult{}, userNotFound()
	}
	reason, err := normalizeReason(command.Reason)
	if err != nil {
		return ResetQuotaResult{}, err
	}
	entryID, err := s.newID()
	if err != nil {
		return ResetQuotaResult{}, internalError(err)
	}

	err = s.tx.WithTransaction(ctx, func(txCtx context.Context) error {
		account, err := s.accounts.FetchByID(txCtx, command.TargetUserID)
		if err != nil {
			return accountError(err)
		}
		if account.IsDeleting() {
			return targetDeleting()
		}
		if err := s.quotaResetter.ResetDaily(txCtx, command.TargetUserID); err != nil {
			return err
		}
		return s.audit.Insert(txCtx, AuditEntry{
			ID:           entryID,
			ActorUserID:  command.ActorUserID,
			Action:       ActionQuotaReset,
			TargetUserID: command.TargetUserID,
			Payload:      map[string]any{"scope": "daily"},
			Reason:       reason,
			RequestID:    command.RequestID,
			ClientIP:     command.ClientIP,
			CreatedAt:    s.now().UTC(),
		})
	})
	if err != nil {
		return ResetQuotaResult{}, transactionError(err)
	}
	return ResetQuotaResult{Status: "reset"}, nil
}

func (s *Service) view(ctx context.Context, account *user.User) (View, error) {
	view := View{
		User: UserView{ID: account.ID, Email: account.Email},
		Plan: plan.Lookup(account.Plan).ID,
	}
	subscription, found, err := s.subscriptions.FindLive(ctx, account.ID)
	if err != nil {
		return View{}, internalError(err)
	}
	if found {
		view.Subscription = subscriptionView(subscription)
	}
	status, err := s.quotas.DailyStatus(ctx, account.ID)
	if err != nil {
		return View{}, err
	}
	remaining := status.Remaining
	if view.Plan == plan.IDFree {
		remaining = 0
	}
	view.DailyQuota = QuotaView{
		Limit:     status.Limit,
		Used:      status.Used,
		Remaining: remaining,
		ResetsAt:  status.ResetsAt,
	}
	return view, nil
}

func (s *Service) findByEmail(ctx context.Context, email string) (*user.User, error) {
	trimmed := strings.TrimSpace(email)
	if trimmed == "" {
		return nil, user.ErrUserNotFound
	}
	if canonical, err := user.CanonicalEmail(trimmed); err == nil {
		account, err := s.accounts.FetchByEmail(ctx, canonical)
		if err == nil {
			return account, nil
		}
		if !errors.Is(err, user.ErrUserNotFound) {
			return nil, err
		}
	}
	return s.accounts.FetchByEmail(ctx, strings.ToLower(trimmed))
}

func subscriptionView(subscription billing.Subscription) *SubscriptionView {
	return &SubscriptionView{
		ID:               subscription.ID,
		PlanID:           subscription.PlanID,
		Provider:         subscription.Provider,
		Status:           string(subscription.Status),
		CurrentPeriodEnd: subscription.CurrentPeriodEnd,
	}
}

func normalizeReason(reason string) (string, error) {
	trimmed := strings.TrimSpace(reason)
	if trimmed == "" || utf8.RuneCountInString(trimmed) > maxReasonRunes {
		return "", apperr.NewError(apperr.CodeInvalidRequest, MsgInvalidReason, nil)
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return "", apperr.NewError(apperr.CodeInvalidRequest, MsgInvalidReason, nil)
		}
	}
	return trimmed, nil
}

func accountError(err error) error {
	if errors.Is(err, user.ErrUserNotFound) {
		return userNotFound()
	}
	return internalError(err)
}

func transactionError(err error) error {
	var appErr *apperr.Error
	if errors.As(err, &appErr) {
		return appErr
	}
	return internalError(err)
}

func userNotFound() error {
	return apperr.NewError(apperr.CodeNotFound, MsgUserNotFound, nil)
}

func targetDeleting() error {
	return apperr.NewError(apperr.CodeConflict, MsgUserDeleting, nil)
}

func internalError(err error) error {
	return apperr.NewError(apperr.CodeInternal, MsgAdminUnavailable, err)
}
