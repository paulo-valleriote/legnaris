package realtime

import (
	"context"
	"time"

	"github.com/coder/websocket"
)

const (
	TicketTTL         = 30 * time.Second
	HeartbeatInterval = 30 * time.Second
	HeartbeatTimeout  = 10 * time.Second
	WriteTimeout      = 10 * time.Second
	ReadLimitBytes    = 16 * 1024
	MaxMessageRunes   = 1000
	MessageRateLimit  = 60
	MessageRateWindow = 10 * time.Second
)

const (
	CloseHeartbeatTimeout websocket.StatusCode = 4000
	CloseSessionExpired   websocket.StatusCode = 4001
	CloseConnectionLimit  websocket.StatusCode = 4002
)

const (
	EventReady        = "ready"
	EventSubscribed   = "subscribed"
	EventUnsubscribed = "unsubscribed"
	EventMessage      = "message"
	EventMessages     = "messages"
	EventDeleted      = "deleted"
	EventError        = "error"
	EventPong         = "pong"
)

const (
	ClientSubscribe   = "subscribe"
	ClientUnsubscribe = "unsubscribe"
	ClientSend        = "send"
	ClientResume      = "resume"
	ClientDelete      = "delete"
	ClientPing        = "ping"
)

const (
	CodeCampaignNotFound = "CAMPAIGN_NOT_FOUND"
	CodeNotSubscribed    = "NOT_SUBSCRIBED"
	CodeInvalidMessage   = "INVALID_MESSAGE"
	CodeMessageTooLong   = "MESSAGE_TOO_LONG"
	CodeMessageEmpty     = "MESSAGE_EMPTY"
	CodeRateLimited      = "RATE_LIMITED"
	CodeMessageNotFound  = "MESSAGE_NOT_FOUND"
	CodeForbidden        = "FORBIDDEN"
	CodeConnectionLimit  = "CONNECTION_LIMIT"
	CodeNotImplemented   = "NOT_IMPLEMENTED"
	CodeInternal         = "INTERNAL"
)

type Member struct {
	UserID   string    `json:"user_id"`
	Role     string    `json:"role"`
	JoinedAt time.Time `json:"joined_at"`
}

type Membership interface {
	Lookup(ctx context.Context, campaignID, userID string) (Member, bool, error)
}

type MembershipFunc func(ctx context.Context, campaignID, userID string) (Member, bool, error)

func (f MembershipFunc) Lookup(ctx context.Context, campaignID, userID string) (Member, bool, error) {
	return f(ctx, campaignID, userID)
}

type MessageLimiter interface {
	Allow(key string, now time.Time) (bool, time.Duration)
}

type ClientEnvelope struct {
	Type         string `json:"type"`
	CampaignID   string `json:"campaign_id,omitempty"`
	ClientID     string `json:"client_id,omitempty"`
	Text         string `json:"text,omitempty"`
	MessageID    string `json:"message_id,omitempty"`
	After        string `json:"after,omitempty"`
	DeletedAfter string `json:"deleted_after,omitempty"`
	Before       string `json:"before,omitempty"`
	Limit        int    `json:"limit,omitempty"`
}

type ReadyEvent struct {
	Type             string    `json:"type"`
	UserID           string    `json:"user_id"`
	SessionExpiresAt time.Time `json:"session_expires_at"`
}

type SubscribedEvent struct {
	Type       string    `json:"type"`
	CampaignID string    `json:"campaign_id"`
	Member     Member    `json:"member"`
	SyncedAt   time.Time `json:"synced_at"`
}

type UnsubscribedEvent struct {
	Type       string `json:"type"`
	CampaignID string `json:"campaign_id"`
	Reason     string `json:"reason,omitempty"`
}

type PongEvent struct {
	Type string `json:"type"`
}

type ErrorEvent struct {
	Type              string `json:"type"`
	Code              string `json:"code"`
	Message           string `json:"message"`
	CampaignID        string `json:"campaign_id,omitempty"`
	ClientID          string `json:"client_id,omitempty"`
	RetryAfterSeconds int    `json:"retry_after_seconds,omitempty"`
}

type ClientError struct {
	Code       string
	Message    string
	RetryAfter time.Duration
}

func (e *ClientError) Error() string {
	return e.Message
}

func NewClientError(code, message string) *ClientError {
	return &ClientError{Code: code, Message: message}
}

type Connection interface {
	UserID() string
	Member(campaignID string) (Member, bool)
	Send(event any) error
}

type Handler interface {
	Handle(ctx context.Context, client Connection, message ClientEnvelope) error
}

type HandlerFunc func(ctx context.Context, client Connection, message ClientEnvelope) error

func (f HandlerFunc) Handle(ctx context.Context, client Connection, message ClientEnvelope) error {
	return f(ctx, client, message)
}
