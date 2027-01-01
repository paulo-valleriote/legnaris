package assistant

import (
	"errors"
	"time"
)

type Status string

const (
	StatusQueued    Status = "queued"
	StatusRunning   Status = "running"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
)

type Step string

const (
	StepQueued         Step = "queued"
	StepReadingSheet   Step = "reading_sheet"
	StepSearchingRules Step = "searching_rules"
	StepChoosing       Step = "choosing"
	StepChecking       Step = "checking"
)

type Result struct {
	Class  string   `bson:"class"`
	From   int      `bson:"from"`
	Advice []Advice `bson:"advice"`
}

type Advice struct {
	ChoiceID  string   `bson:"choice_id" json:"choice_id"`
	Suggested []string `bson:"suggested" json:"suggested"`
	Options   []Reason `bson:"options" json:"options"`
}

type Reason struct {
	OptionID  string `bson:"option_id" json:"option_id"`
	Text      string `bson:"reason" json:"reason"`
	PassageID string `bson:"passage_id" json:"passage_id"`
}

const (
	DailyRequests = 5
	DailyStarts   = 10
	Retention     = 24 * time.Hour
)

var (
	ErrNotFound     = errors.New("level up job not found")
	ErrActiveExists = errors.New("level up job already in progress")
)

type Job struct {
	ID           string    `bson:"_id"`
	UserID       string    `bson:"user_id"`
	SheetID      string    `bson:"sheet_id"`
	SheetVersion int       `bson:"sheet_version"`
	Locale       string    `bson:"locale"`
	Request      string    `bson:"request,omitempty"`
	Status       Status    `bson:"status"`
	Step         Step      `bson:"step"`
	ErrorCode    string    `bson:"error_code,omitempty"`
	Result       *Result   `bson:"result,omitempty"`
	ActiveUserID string    `bson:"active_user_id,omitempty"`
	DayUTC       string    `bson:"day_utc"`
	CreatedAt    time.Time `bson:"created_at"`
	ExpiresAt    time.Time `bson:"expires_at"`

	LeaseUntil        time.Time `bson:"lease_until,omitempty"`
	ReapLeaseUntil    time.Time `bson:"reap_lease_until,omitempty"`
	ReapAttempts      int       `bson:"reap_attempts,omitempty"`
	PublishLeaseUntil time.Time `bson:"publish_lease_until,omitempty"`
	PublishAttempts   int       `bson:"publish_attempts,omitempty"`

	PromptTokens     int      `bson:"prompt_tokens,omitempty"`
	CompletionTokens int      `bson:"completion_tokens,omitempty"`
	TotalTokens      int      `bson:"total_tokens,omitempty"`
	CostUSD          *float64 `bson:"cost_usd,omitempty"`
}
