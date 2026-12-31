package feedback

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	CategoryBug      = "bug"
	CategoryIdea     = "idea"
	CategoryQuestion = "question"

	MaxMessageRunes = 2000
	maxPageRunes    = 200
	maxVersionRunes = 64
	maxBrowserRunes = 300

	DailyNotificationCap = 20
	SubmissionsPerHour   = 5

	MsgCategory    = "category must be bug, idea or question"
	MsgMessage     = "message must be between 1 and 2000 characters"
	MsgRateLimited = "too much feedback; retry later"
)

type Entry struct {
	ID         string    `bson:"_id"`
	UserID     string    `bson:"user_id"`
	Category   string    `bson:"category"`
	Message    string    `bson:"message"`
	Page       string    `bson:"page"`
	AppVersion string    `bson:"app_version"`
	Browser    string    `bson:"browser"`
	CreatedAt  time.Time `bson:"created_at"`
}

type Command struct {
	Category   string
	Message    string
	Page       string
	AppVersion string
	Browser    string
}

type Store interface {
	Insert(ctx context.Context, entry Entry) error
}

type Notifier interface {
	Notify(ctx context.Context, entry Entry) error
}

func validCategory(category string) bool {
	switch category {
	case CategoryBug, CategoryIdea, CategoryQuestion:
		return true
	default:
		return false
	}
}

func validMessage(message string) bool {
	length := utf8.RuneCountInString(message)
	return length > 0 && length <= MaxMessageRunes
}

var uuidSegment = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)

func routeOf(page string) string {
	if cut := strings.IndexAny(page, "?#"); cut >= 0 {
		page = page[:cut]
	}
	if !strings.HasPrefix(page, "/") || strings.HasPrefix(page, "//") {
		return ""
	}
	if strings.HasPrefix(page, "/join/") {
		return "/join/:code"
	}
	return truncate(uuidSegment.ReplaceAllString(page, ":id"), maxPageRunes)
}

func truncate(value string, limit int) string {
	if utf8.RuneCountInString(value) <= limit {
		return value
	}
	return string([]rune(value)[:limit])
}
