package analytics

import (
	"time"

	"legnaris/backend/internal/events"
	sharedjson "legnaris/backend/shared/json"
)

const (
	TypeGenerationAccepted  = "generation.accepted"
	TypeGenerationSucceeded = "generation.succeeded"
	TypeGenerationFailed    = "generation.failed"
	TypeQuotaExhausted      = "quota.exhausted"
	TypeUserDeleted         = "user.deleted"

	AggregateTypeUser  = "user"
	AggregateTypeQuota = "quota"

	ResultStored    = "stored"
	ResultDuplicate = "duplicate"

	DeadInvalidEvent   = "invalid_event"
	DeadUnknownType    = "unknown_type"
	DeadRetryExhausted = "retry_exhausted"
)

type Event struct {
	ID         string    `bson:"_id"`
	Type       string    `bson:"type"`
	Version    int       `bson:"version"`
	OccurredAt time.Time `bson:"occurred_at"`
	ActorID    *string   `bson:"actor_id"`
	Aggregate  Aggregate `bson:"aggregate"`
	Data       any       `bson:"data"`
	ReceivedAt time.Time `bson:"received_at"`
}

type Aggregate struct {
	Type    string  `bson:"type"`
	ID      *string `bson:"id"`
	Version int64   `bson:"version"`
}

func eventOf(envelope events.Envelope, receivedAt time.Time) Event {
	var data any
	if len(envelope.Data) > 0 {
		_ = sharedjson.DecodeBytes(envelope.Data, &data)
	}
	return Event{
		ID:         envelope.ID,
		Type:       envelope.Type,
		Version:    envelope.Version,
		OccurredAt: envelope.OccurredAt.UTC(),
		ActorID:    envelope.ActorID,
		Aggregate: Aggregate{
			Type:    envelope.Aggregate.Type,
			ID:      stringPointer(envelope.Aggregate.ID),
			Version: envelope.Aggregate.Version,
		},
		Data:       data,
		ReceivedAt: receivedAt,
	}
}

func stringPointer(value string) *string {
	return &value
}
