package chat

import (
	"context"
	"errors"
	"time"
)

const (
	RoleGM       = "gm"
	MaxTextRunes = 1000
	HistoryLimit = 50
	ResumeLimit  = 100
)

var (
	ErrCampaignNotFound    = errors.New("chat: campaign not found")
	ErrMessageEmpty        = errors.New("chat: message is empty")
	ErrMessageTooLong      = errors.New("chat: message is too long")
	ErrMessageNotFound     = errors.New("chat: message not found")
	ErrInvalidLimit        = errors.New("chat: invalid limit")
	ErrInvalidCursor       = errors.New("chat: invalid cursor")
	ErrInvalidDeletedAfter = errors.New("chat: invalid deleted_after")
	ErrAuthorUnavailable   = errors.New("chat: author is unavailable")
	ErrForbidden           = errors.New("chat: action is forbidden")
	ErrAuthorNotFound      = errors.New("chat: author not found")
)

type Member struct {
	UserID   string
	Role     string
	JoinedAt time.Time
}

type Membership interface {
	Lookup(ctx context.Context, campaignID, userID string) (Member, bool, error)
}

type UserLookup interface {
	Username(ctx context.Context, userID string) (string, error)
}

type Message struct {
	ID             string     `bson:"_id"`
	CampaignID     string     `bson:"campaign_id"`
	AuthorID       string     `bson:"author_id"`
	AuthorUsername string     `bson:"author_username"`
	AuthorRole     string     `bson:"author_role"`
	Text           string     `bson:"text"`
	CreatedAt      time.Time  `bson:"created_at"`
	Deleted        bool       `bson:"deleted"`
	DeletedAt      *time.Time `bson:"deleted_at,omitempty"`
	DeletedBy      string     `bson:"deleted_by,omitempty"`
}

type Cursor struct {
	CreatedAt time.Time
	ID        string
}

type Store interface {
	Insert(ctx context.Context, message Message) error
	Fetch(ctx context.Context, campaignID, messageID string) (Message, error)
	Delete(ctx context.Context, campaignID, messageID string, at time.Time, by string) (Message, error)
	History(ctx context.Context, campaignID string, joinedAt time.Time, before *Cursor, limit int) ([]Message, bool, error)
	After(ctx context.Context, campaignID string, joinedAt time.Time, after Cursor, limit int) ([]Message, bool, error)
	DeletedAfter(ctx context.Context, campaignID string, joinedAt, after time.Time, limit int) ([]Message, bool, error)
}

type AuthorView struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	Deleted  bool   `json:"deleted"`
}

type MessageView struct {
	ID         string     `json:"id"`
	CampaignID string     `json:"campaign_id"`
	Author     AuthorView `json:"author"`
	Text       string     `json:"text"`
	CreatedAt  time.Time  `json:"created_at"`
	Deleted    bool       `json:"deleted"`
}

type MessagePage struct {
	Messages       []MessageView
	HasMore        bool
	DeletedHasMore bool
	DeletedCursor  *time.Time
	AfterCursor    string
	SyncedAt       time.Time
}

type HistoryView struct {
	CampaignID string        `json:"campaign_id"`
	Messages   []MessageView `json:"messages"`
	HasMore    bool          `json:"has_more"`
}

type SendCommand struct {
	CampaignID string
	UserID     string
	ClientID   string
	Text       string
}

type HistoryQuery struct {
	CampaignID string
	UserID     string
	Before     string
	Limit      int
}

type ResumeQuery struct {
	CampaignID   string
	UserID       string
	After        string
	DeletedAfter string
	Limit        int
}

type DeleteCommand struct {
	CampaignID string
	UserID     string
	MessageID  string
}

type MessageEvent struct {
	Type       string      `json:"type"`
	CampaignID string      `json:"campaign_id"`
	ClientID   string      `json:"client_id,omitempty"`
	Message    MessageView `json:"message"`
}

type MessagesEvent struct {
	Type           string        `json:"type"`
	CampaignID     string        `json:"campaign_id"`
	Messages       []MessageView `json:"messages"`
	HasMore        bool          `json:"has_more"`
	DeletedHasMore bool          `json:"deleted_has_more"`
	DeletedCursor  *time.Time    `json:"deleted_cursor,omitempty"`
	AfterCursor    string        `json:"after_cursor,omitempty"`
	SyncedAt       time.Time     `json:"synced_at"`
}

type DeletedEvent struct {
	Type       string      `json:"type"`
	CampaignID string      `json:"campaign_id"`
	Message    MessageView `json:"message"`
}
