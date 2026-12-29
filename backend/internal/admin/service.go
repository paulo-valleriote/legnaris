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
	comps         CompStore
	planSync      PlanSyncer
	refunds       RefundStore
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
	comps CompStore,
	planSync PlanSyncer,
	refunds RefundStore,
	tx Transactor,
	opts ...Option,
) *Service {
	service := &Service{
		accounts:      accounts,
		subscriptions: subscriptions,
		quotas:        quotas,
		quotaResetter: quotaResetter,
		audit:         audit,
		comps:         comps,
		planSync:      planSync,
		refunds:       refunds,
		tx:            tx,
		now:           time.Now,
		newID:         idgen.New,
	}
	for _, opt := range opts {
		opt(service)
	}
	return service
}

func (s *Service) ViewByID(ctx context.Context, command ViewByIDCommand) (View, error) {
	if err := idgen.Validate(command.TargetUserID); err != nil {
		return View{}, userNotFound()
	}
	account, err := s.accounts.FetchByID(ctx, command.TargetUserID)
	if err != nil {
		return View{}, accountError(err)
	}
	return s.auditedView(ctx, account, AuditEntry{
		ActorUserID: command.ActorUserID,
		Payload:     map[string]any{"lookup": lookupByID},
		RequestID:   command.RequestID,
		ClientIP:    command.ClientIP,
	})
}

func (s *Service) ViewByEmail(ctx context.Context, command ViewByEmailCommand) (View, error) {
	account, err := s.findByEmail(ctx, command.Email)
	if err != nil {
		return View{}, accountError(err)
	}
	return s.auditedView(ctx, account, AuditEntry{
		ActorUserID: command.ActorUserID,
		Payload:     map[string]any{"lookup": lookupByEmail},
		RequestID:   command.RequestID,
		ClientIP:    command.ClientIP,
	})
}

func (s *Service) auditedView(ctx context.Context, account *user.User, entry AuditEntry) (View, error) {
	view, err := s.view(ctx, account)
	if err != nil {
		return View{}, err
	}
	entryID, err := s.newID()
	if err != nil {
		return View{}, internalError(err)
	}
	entry.ID = entryID
	entry.Action = ActionUserView
	entry.TargetUserID = account.ID
	entry.CreatedAt = s.now().UTC()
	if err := s.audit.Insert(ctx, entry); err != nil {
		return View{}, internalError(err)
	}
	return view, nil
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

func (s *Service) PrecheckResetQuota(ctx context.Context, command ResetQuotaCommand) error {
	if err := idgen.Validate(command.TargetUserID); err != nil {
		return userNotFound()
	}
	if _, err := normalizeReason(command.Reason); err != nil {
		return err
	}
	return s.precheckTarget(ctx, command.TargetUserID)
}

func (s *Service) PrecheckGrantComp(ctx context.Context, command GrantCompCommand) error {
	if err := idgen.Validate(command.TargetUserID); err != nil {
		return userNotFound()
	}
	if _, err := normalizeReason(command.Reason); err != nil {
		return err
	}
	if command.PlanID != plan.IDPaid || plan.Lookup(command.PlanID).ID != plan.IDPaid {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgCompPlanInvalid, nil)
	}
	now := s.now().UTC()
	if err := validateCompExpiry(command.ExpiresAt.UTC(), now); err != nil {
		return err
	}
	if err := s.precheckTarget(ctx, command.TargetUserID); err != nil {
		return err
	}
	live, found, err := s.comps.FindLive(ctx, command.TargetUserID)
	if err != nil {
		return internalError(err)
	}
	if found && (live.Provider != billing.ProviderComp || live.CurrentPeriodEnd == nil || live.CurrentPeriodEnd.After(now)) {
		return compConflict(MsgCompLiveExists)
	}
	return nil
}

func (s *Service) PrecheckRevokeComp(ctx context.Context, command RevokeCompCommand) error {
	if err := idgen.Validate(command.TargetUserID); err != nil {
		return userNotFound()
	}
	if _, err := normalizeReason(command.Reason); err != nil {
		return err
	}
	if err := s.precheckTarget(ctx, command.TargetUserID); err != nil {
		return err
	}
	_, found, err := s.comps.LatestComp(ctx, command.TargetUserID)
	if err != nil {
		return internalError(err)
	}
	if !found {
		return compConflict(MsgCompNotFound)
	}
	return nil
}

func (s *Service) PrecheckRefund(ctx context.Context, command RefundCommand) error {
	if err := idgen.Validate(command.TargetUserID); err != nil {
		return userNotFound()
	}
	if _, err := normalizeReason(command.Reason); err != nil {
		return err
	}
	if err := s.precheckTarget(ctx, command.TargetUserID); err != nil {
		return err
	}
	live, found, err := s.refunds.FindLive(ctx, command.TargetUserID)
	if err != nil {
		return internalError(err)
	}
	if !found {
		return refundDenied(billing.ReasonNotSubscribed)
	}
	if denial := billing.RefundDenial(live, s.now().UTC(), command.Override); denial != "" {
		return refundDenied(denial)
	}
	return nil
}

func (s *Service) precheckTarget(ctx context.Context, targetID string) error {
	account, err := s.accounts.FetchByID(ctx, targetID)
	if err != nil {
		return accountError(err)
	}
	if account.IsDeleting() {
		return targetDeleting()
	}
	return nil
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

const (
	compMinimumExpiry = time.Hour
	compMaximumExpiry = 365 * 24 * time.Hour
)

func validateCompExpiry(expiresAt, now time.Time) error {
	if !expiresAt.After(now.Add(compMinimumExpiry)) {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgCompExpiryTooSoon, nil)
	}
	if expiresAt.After(now.Add(compMaximumExpiry)) {
		return apperr.NewError(apperr.CodeInvalidRequest, MsgCompExpiryTooFar, nil)
	}
	return nil
}

func (s *Service) GrantComp(ctx context.Context, command GrantCompCommand) (GrantCompResult, error) {
	if err := idgen.Validate(command.TargetUserID); err != nil {
		return GrantCompResult{}, userNotFound()
	}
	reason, err := normalizeReason(command.Reason)
	if err != nil {
		return GrantCompResult{}, err
	}
	if command.PlanID != plan.IDPaid || plan.Lookup(command.PlanID).ID != plan.IDPaid {
		return GrantCompResult{}, apperr.NewError(apperr.CodeInvalidRequest, MsgCompPlanInvalid, nil)
	}
	now := s.now().UTC()
	expiresAt := command.ExpiresAt.UTC()
	if err := validateCompExpiry(expiresAt, now); err != nil {
		return GrantCompResult{}, err
	}
	subID, err := s.newID()
	if err != nil {
		return GrantCompResult{}, internalError(err)
	}
	auditID, err := s.newID()
	if err != nil {
		return GrantCompResult{}, internalError(err)
	}

	var granted billing.Subscription
	err = s.tx.WithTransaction(ctx, func(txCtx context.Context) error {
		return s.grantCompTx(txCtx, command, now, expiresAt, subID, auditID, reason, &granted)
	})
	if err != nil {
		return GrantCompResult{}, transactionError(err)
	}
	return GrantCompResult{Status: "granted", Subscription: compView(granted)}, nil
}

func (s *Service) grantCompTx(
	ctx context.Context,
	command GrantCompCommand,
	now, expiresAt time.Time,
	subID, auditID, reason string,
	granted *billing.Subscription,
) error {
	account, err := s.accounts.FetchByID(ctx, command.TargetUserID)
	if err != nil {
		return accountError(err)
	}
	if account.IsDeleting() {
		return targetDeleting()
	}
	if err := s.clearExpiredComp(ctx, command.TargetUserID, now); err != nil {
		return err
	}

	*granted = billing.Subscription{
		ID:               subID,
		UserID:           command.TargetUserID,
		PlanID:           plan.IDPaid,
		Provider:         billing.ProviderComp,
		Status:           billing.StatusActive,
		CurrentPeriodEnd: &expiresAt,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := s.comps.InsertComp(ctx, *granted); err != nil {
		if errors.Is(err, billing.ErrLiveCompExists) {
			return compConflict(MsgCompLiveExists)
		}
		return internalError(err)
	}
	if _, err := s.planSync.Sync(ctx, command.TargetUserID, accountPlanOf(account), now); err != nil {
		return internalError(err)
	}
	return s.audit.Insert(ctx, AuditEntry{
		ID:           auditID,
		ActorUserID:  command.ActorUserID,
		Action:       ActionCompGrant,
		TargetUserID: command.TargetUserID,
		Payload:      map[string]any{"plan_id": plan.IDPaid, "expires_at": expiresAt.Format(time.RFC3339)},
		Reason:       reason,
		RequestID:    command.RequestID,
		ClientIP:     command.ClientIP,
		CreatedAt:    now,
	})
}

func (s *Service) clearExpiredComp(ctx context.Context, userID string, now time.Time) error {
	live, found, err := s.comps.FindLive(ctx, userID)
	if err != nil {
		return internalError(err)
	}
	if !found {
		return nil
	}
	if live.Provider != billing.ProviderComp {
		return compConflict(MsgCompLiveExists)
	}
	if live.CurrentPeriodEnd == nil || live.CurrentPeriodEnd.After(now) {
		return compConflict(MsgCompLiveExists)
	}
	canceled, err := s.comps.CancelComp(ctx, live.ID, now)
	if err != nil {
		return internalError(err)
	}
	if !canceled {
		return compConflict(MsgCompChanged)
	}
	return nil
}

func (s *Service) RevokeComp(ctx context.Context, command RevokeCompCommand) (RevokeCompResult, error) {
	if err := idgen.Validate(command.TargetUserID); err != nil {
		return RevokeCompResult{}, userNotFound()
	}
	reason, err := normalizeReason(command.Reason)
	if err != nil {
		return RevokeCompResult{}, err
	}
	now := s.now().UTC()
	auditID, err := s.newID()
	if err != nil {
		return RevokeCompResult{}, internalError(err)
	}
	err = s.tx.WithTransaction(ctx, func(txCtx context.Context) error {
		return s.revokeCompTx(txCtx, command, now, auditID, reason)
	})
	if err != nil {
		return RevokeCompResult{}, transactionError(err)
	}
	return RevokeCompResult{Status: "canceled"}, nil
}

func (s *Service) revokeCompTx(ctx context.Context, command RevokeCompCommand, now time.Time, auditID, reason string) error {
	account, err := s.accounts.FetchByID(ctx, command.TargetUserID)
	if err != nil {
		return accountError(err)
	}
	if account.IsDeleting() {
		return targetDeleting()
	}
	latest, found, err := s.comps.LatestComp(ctx, command.TargetUserID)
	if err != nil {
		return internalError(err)
	}
	if !found {
		return compConflict(MsgCompNotFound)
	}
	if err := s.cancelComp(ctx, latest, command.TargetUserID, now); err != nil {
		return err
	}
	if _, err := s.planSync.Sync(ctx, command.TargetUserID, accountPlanOf(account), now); err != nil {
		return internalError(err)
	}
	return s.audit.Insert(ctx, AuditEntry{
		ID:           auditID,
		ActorUserID:  command.ActorUserID,
		Action:       ActionCompRevoke,
		TargetUserID: command.TargetUserID,
		Payload:      map[string]any{"plan_id": latest.PlanID},
		Reason:       reason,
		RequestID:    command.RequestID,
		ClientIP:     command.ClientIP,
		CreatedAt:    now,
	})
}

func (s *Service) cancelComp(ctx context.Context, latest billing.Subscription, userID string, now time.Time) error {
	if latest.Status == billing.StatusCanceled {
		return nil
	}
	canceled, err := s.comps.CancelComp(ctx, latest.ID, now)
	if err != nil {
		return internalError(err)
	}
	if canceled {
		return nil
	}
	current, found, err := s.comps.LatestComp(ctx, userID)
	if err != nil {
		return internalError(err)
	}
	if !found || current.Status != billing.StatusCanceled {
		return compConflict(MsgCompChanged)
	}
	return nil
}

func compView(subscription billing.Subscription) *CompView {
	return &CompView{
		ID:               subscription.ID,
		PlanID:           subscription.PlanID,
		Provider:         subscription.Provider,
		Status:           string(subscription.Status),
		CurrentPeriodEnd: subscription.CurrentPeriodEnd,
	}
}

func compConflict(message string) error {
	return apperr.NewError(apperr.CodeConflict, message, nil)
}

func accountPlanOf(account *user.User) billing.AccountPlan {
	return billing.AccountPlan{
		Exists:      account != nil,
		Deleting:    account != nil && account.IsDeleting(),
		Plan:        account.Plan,
		PlanVersion: account.PlanVersion,
	}
}

func (s *Service) Refund(ctx context.Context, command RefundCommand) (RefundResult, error) {
	if err := idgen.Validate(command.TargetUserID); err != nil {
		return RefundResult{}, userNotFound()
	}
	reason, err := normalizeReason(command.Reason)
	if err != nil {
		return RefundResult{}, err
	}
	now := s.now().UTC()
	auditID, err := s.newID()
	if err != nil {
		return RefundResult{}, internalError(err)
	}
	err = s.tx.WithTransaction(ctx, func(txCtx context.Context) error {
		account, err := s.accounts.FetchByID(txCtx, command.TargetUserID)
		if err != nil {
			return accountError(err)
		}
		if account.IsDeleting() {
			return targetDeleting()
		}
		live, found, err := s.refunds.FindLive(txCtx, command.TargetUserID)
		if err != nil {
			return internalError(err)
		}
		if !found {
			return refundDenied(billing.ReasonNotSubscribed)
		}
		if denial := billing.RefundDenial(live, now, command.Override); denial != "" {
			return refundDenied(denial)
		}
		requested, err := s.refunds.RequestRefund(txCtx, live.ID, now)
		if err != nil {
			return internalError(err)
		}
		if !requested {
			return refundDenied(billing.ReasonAlreadyUsed)
		}
		return s.audit.Insert(txCtx, AuditEntry{
			ID:           auditID,
			ActorUserID:  command.ActorUserID,
			Action:       ActionRefundRequest,
			TargetUserID: command.TargetUserID,
			Payload:      map[string]any{"subscription_id": live.ID, "override": command.Override},
			Reason:       reason,
			RequestID:    command.RequestID,
			ClientIP:     command.ClientIP,
			CreatedAt:    now,
		})
	})
	if err != nil {
		return RefundResult{}, transactionError(err)
	}
	return RefundResult{Status: "requested"}, nil
}

func refundDenied(reason string) error {
	return apperr.NewError(apperr.CodeRefundNotEligible, billing.MsgRefundNotEligible, nil).
		WithDetails(map[string]any{"reason": reason})
}
