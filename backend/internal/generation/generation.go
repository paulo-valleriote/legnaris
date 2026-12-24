package generation

import (
	"time"
)

type Status string

const (
	StatusQueued    Status = "queued"
	StatusRunning   Status = "running"
	StatusSucceeded Status = "succeeded"
	StatusFailed    Status = "failed"
	StatusAccepted  Status = "accepted"
)

const (
	ReservationDaily = "daily"
)

const (
	ErrorCodePublishFailed       = "publish_failed"
	ErrorCodeProviderUnavailable = "provider_unavailable"
	ErrorCodeProviderFailed      = "provider_failed"
	ErrorCodeInvalidOutput       = "invalid_output"
	ErrorCodeTemplateUnavailable = "template_unavailable"
	ErrorCodeLeaseExpired        = "lease_expired"
)

const (
	Retention        = 24 * time.Hour
	MinConceptLength = 10
	MaxConceptLength = 1000
	MinPartyLevel    = 1
	MaxPartyLevel    = 20
	RepublishAge     = 10 * time.Second
)

const (
	MaxSchemaRetries = 2
	MaxToolRounds    = 2
	MaxProviderCalls = 1 + MaxSchemaRetries
	MaxToolCalls     = MaxProviderCalls + MaxToolRounds
	TransportRetries = 1
	TransportBackoff = 500 * time.Millisecond
	MaxOutputTokens  = 8000
	Temperature      = 1.0
	ReapInterval     = 10 * time.Second

	leaseMargin = 20 * time.Second
)

func LeaseDurationFor(llmTimeout time.Duration) time.Duration {
	return LeaseDurationForCalls(llmTimeout, MaxProviderCalls)
}

func LeaseDurationForCalls(llmTimeout time.Duration, calls int) time.Duration {
	return jobBudgetForCalls(llmTimeout, calls) + settleTimeout + leaseMargin
}

func jobBudgetFor(llmTimeout time.Duration) time.Duration {
	return jobBudgetForCalls(llmTimeout, MaxProviderCalls)
}

func jobBudgetForCalls(llmTimeout time.Duration, calls int) time.Duration {
	backoffs := time.Duration(calls-1) * TransportBackoff
	return time.Duration(calls)*llmTimeout + backoffs
}

func ProviderCallsFor(toolsEnabled bool) int {
	if toolsEnabled {
		return MaxToolCalls
	}
	return MaxProviderCalls
}

type Reservation struct {
	Kind   string `bson:"kind"`
	DayUTC string `bson:"day_utc,omitempty"`
}

type Document struct {
	ID                string         `bson:"_id"`
	UserID            string         `bson:"user_id"`
	TemplateID        string         `bson:"template_id"`
	Kind              string         `bson:"kind"`
	Concept           string         `bson:"concept"`
	Status            Status         `bson:"status"`
	ActiveUserID      string         `bson:"active_user_id,omitempty"`
	Attempts          int            `bson:"attempts"`
	LeaseUntil        *time.Time     `bson:"lease_until,omitempty"`
	PublishLeaseUntil *time.Time     `bson:"publish_lease_until,omitempty"`
	PublishAttempts   int            `bson:"publish_attempts"`
	ReapAttempts      int            `bson:"reap_attempts"`
	Values            map[string]any `bson:"values,omitempty"`
	ErrorCode         string         `bson:"error_code,omitempty"`
	SheetID           string         `bson:"sheet_id,omitempty"`
	PromptVersion     string         `bson:"prompt_version,omitempty"`
	CatalogVersion    string         `bson:"catalog_version,omitempty"`
	Model             string         `bson:"model,omitempty"`
	SpellSeed         int64          `bson:"spell_seed,omitempty"`
	PartyLevel        *int           `bson:"party_level,omitempty"`
	Threat            string         `bson:"threat,omitempty"`
	Quota             Reservation    `bson:"quota"`
	CreatedAt         time.Time      `bson:"created_at"`
	FinishedAt        *time.Time     `bson:"finished_at,omitempty"`
	DiscardedAt       *time.Time     `bson:"discarded_at,omitempty"`
	ExpiresAt         time.Time      `bson:"expires_at"`
}

type View struct {
	ID            string
	Status        Status
	Kind          string
	TemplateID    string
	Concept       string
	Values        map[string]any
	ErrorCode     string
	SuggestedName *string
	SheetID       string
	PartyLevel    *int
	Threat        string
	CreatedAt     time.Time
	FinishedAt    *time.Time
}

type Message struct {
	ID   string `json:"generation_id"`
	Kind string `json:"kind"`
}

type Metadata struct {
	PromptVersion        string
	CatalogVersion       string
	Model                string
	MechanicalViolations int
	Seed                 int64
	FinishedAt           time.Time
}

const (
	MsgDisabled            = "generation is currently unavailable"
	MsgUnavailable         = "generation is unavailable"
	MsgKindInvalid         = "generation kind must be character, npc or enemy"
	MsgConceptLength       = "concept must be between 10 and 1000 characters"
	MsgPartyLevelRange     = "partyLevel must be between 1 and 20"
	MsgThreatInvalid       = "threat must be civilian, standard, strong or legendary"
	MsgTemplateKind        = "template does not accept this sheet kind"
	MsgTemplateState       = "template is not available in this environment"
	MsgTemplateRetired     = "template is retired and cannot start new generations"
	MsgIDInvalid           = "generation id must be a canonical UUID v7"
	MsgNotFound            = "generation not found"
	MsgValuesRequired      = "sheet values are required"
	MsgNotAcceptable       = "generation is not ready to accept"
	MsgInProgress          = "a generation is already in progress"
	MsgCapReached          = "the daily generation capacity is reached; try again tomorrow"
	MsgOwnerNotProvided    = "authenticated user is required"
	MsgPlanUpgradeRequired = "AI generation requires a paid plan"
	MsgNotDiscardable      = "only a succeeded generation can be discarded"
)
