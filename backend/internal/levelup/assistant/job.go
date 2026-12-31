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
	ActiveUserID string    `bson:"active_user_id,omitempty"`
	DayUTC       string    `bson:"day_utc"`
	CreatedAt    time.Time `bson:"created_at"`
	ExpiresAt    time.Time `bson:"expires_at"`
}
