package admin

import (
	"context"
	"time"

	"legnaris/backend/internal/billing"
	"legnaris/backend/internal/quota"
	"legnaris/backend/internal/user"
)

const (
	ActionQuotaReset    = "quota.reset"
	ActionCompGrant     = "comp.grant"
	ActionCompRevoke    = "comp.revoke"
	ActionRefundRequest = "refund.request"
	ActionUserView      = "user.view"

	lookupByID    = "id"
	lookupByEmail = "email"

	auditCollection = "admin_audit"

	MsgUserNotFound     = "user not found"
	MsgUserDeleting     = "account is being deleted"
	MsgInvalidReason    = "reason is required"
	MsgAdminUnavailable = "admin operation failed"

	MsgCompPlanInvalid   = "plan must be a paid plan"
	MsgCompExpiryTooSoon = "expiry must be at least one hour ahead"
	MsgCompExpiryTooFar  = "expiry must be at most 365 days ahead"
	MsgCompLiveExists    = "a live subscription already exists"
	MsgCompNotFound      = "no comp subscription was found"
	MsgCompChanged       = "the comp subscription changed concurrently"
)

type AccountReader interface {
	FetchByID(ctx context.Context, id string) (*user.User, error)
	FetchByEmail(ctx context.Context, email string) (*user.User, error)
}

type SubscriptionReader interface {
	FindLive(ctx context.Context, userID string) (billing.Subscription, bool, error)
}

type QuotaReader interface {
	DailyStatus(ctx context.Context, userID string) (quota.DailyStatus, error)
}

type CompStore interface {
	FindLive(ctx context.Context, userID string) (billing.Subscription, bool, error)
	LatestComp(ctx context.Context, userID string) (billing.Subscription, bool, error)
	InsertComp(ctx context.Context, sub billing.Subscription) error
	CancelComp(ctx context.Context, id string, now time.Time) (bool, error)
}

type PlanSyncer interface {
	Sync(ctx context.Context, userID string, account billing.AccountPlan, now time.Time) (bool, error)
}

type RefundStore interface {
	FindLive(ctx context.Context, userID string) (billing.Subscription, bool, error)
	RequestRefund(ctx context.Context, id string, now time.Time) (bool, error)
}

type QuotaResetter interface {
	ResetDaily(ctx context.Context, userID string) error
}

type AuditStore interface {
	Insert(ctx context.Context, entry AuditEntry) error
}

type Transactor interface {
	WithTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type AuditEntry struct {
	ID           string         `bson:"_id"`
	ActorUserID  string         `bson:"actor_user_id"`
	Action       string         `bson:"action"`
	TargetUserID string         `bson:"target_user_id"`
	Payload      map[string]any `bson:"payload"`
	Reason       string         `bson:"reason"`
	RequestID    string         `bson:"request_id"`
	ClientIP     string         `bson:"client_ip"`
	CreatedAt    time.Time      `bson:"created_at"`
}

type View struct {
	User         UserView          `json:"user"`
	Plan         string            `json:"plan"`
	Subscription *SubscriptionView `json:"subscription"`
	DailyQuota   QuotaView         `json:"daily_quota"`
}

type UserView struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

type SubscriptionView struct {
	ID               string     `json:"id"`
	PlanID           string     `json:"plan_id"`
	Provider         string     `json:"provider"`
	Status           string     `json:"status"`
	CurrentPeriodEnd *time.Time `json:"current_period_end"`
}

type QuotaView struct {
	Limit     int       `json:"limit"`
	Used      int       `json:"used"`
	Remaining int       `json:"remaining"`
	ResetsAt  time.Time `json:"resets_at"`
}

type ViewByIDCommand struct {
	ActorUserID  string
	TargetUserID string
	RequestID    string
	ClientIP     string
}

type ViewByEmailCommand struct {
	ActorUserID string
	Email       string
	RequestID   string
	ClientIP    string
}

type ResetQuotaCommand struct {
	ActorUserID  string
	TargetUserID string
	Reason       string
	RequestID    string
	ClientIP     string
}

type ResetQuotaResult struct {
	Status string `json:"status"`
}

type GrantCompCommand struct {
	ActorUserID  string
	TargetUserID string
	PlanID       string
	ExpiresAt    time.Time
	Reason       string
	RequestID    string
	ClientIP     string
}

type GrantCompResult struct {
	Status       string    `json:"status"`
	Subscription *CompView `json:"subscription,omitempty"`
}

type CompView struct {
	ID               string     `json:"id"`
	PlanID           string     `json:"plan_id"`
	Provider         string     `json:"provider"`
	Status           string     `json:"status"`
	CurrentPeriodEnd *time.Time `json:"current_period_end"`
}

type RevokeCompCommand struct {
	ActorUserID  string
	TargetUserID string
	Reason       string
	RequestID    string
	ClientIP     string
}

type RevokeCompResult struct {
	Status string `json:"status"`
}

type RefundCommand struct {
	ActorUserID  string
	TargetUserID string
	Override     bool
	Reason       string
	RequestID    string
	ClientIP     string
}

type RefundResult struct {
	Status string `json:"status"`
}
