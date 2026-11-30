package analytics

import (
	"context"
	"errors"
	"fmt"
	"time"

	"legnaris/backend/internal/events"
	"legnaris/backend/shared/idgen"
	sharedjson "legnaris/backend/shared/json"
)

var ErrInvalidEvent = errors.New("invalid analytics event")

var ErrUnknownType = errors.New("unknown analytics event type")

type Store interface {
	Insert(ctx context.Context, event Event) (bool, error)
	Anonymize(ctx context.Context, userID string, event Event) (AnonymizeResult, error)
}

type AnonymizeResult struct {
	Updated   int64
	Duplicate bool
}

type Observer interface {
	EventStored(eventType, result string)
	Duplicate()
	Dead(reason string)
	Anonymized(rows int64)
}

type NoOpObserver struct{}

func (NoOpObserver) EventStored(string, string) {}

func (NoOpObserver) Duplicate() {}

func (NoOpObserver) Dead(string) {}

func (NoOpObserver) Anonymized(int64) {}

type Service struct {
	store    Store
	observer Observer
	now      func() time.Time
}

func NewService(store Store, observer Observer, now func() time.Time) *Service {
	if observer == nil {
		observer = NoOpObserver{}
	}
	if now == nil {
		now = time.Now
	}
	return &Service{store: store, observer: observer, now: now}
}

func (s *Service) Process(ctx context.Context, body []byte) error {
	envelope, err := events.Decode(body)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidEvent, err)
	}
	if err := validateEnvelope(envelope); err != nil {
		return err
	}
	if !knownType(envelope.Type) {
		return fmt.Errorf("%w: %s", ErrUnknownType, envelope.Type)
	}
	var data any
	if len(envelope.Data) > 0 {
		if err := sharedjson.DecodeBytes(envelope.Data, &data); err != nil {
			return fmt.Errorf("%w: data: %w", ErrInvalidEvent, err)
		}
	}
	event := eventOf(envelope, s.now().UTC())
	if event.Type == TypeUserDeleted {
		return s.anonymize(ctx, event)
	}
	inserted, err := s.store.Insert(ctx, event)
	if err != nil {
		return fmt.Errorf("store analytics event %s: %w", event.Type, err)
	}
	if !inserted {
		s.observer.EventStored(event.Type, ResultDuplicate)
		s.observer.Duplicate()
		return nil
	}
	s.observer.EventStored(event.Type, ResultStored)
	return nil
}

func (s *Service) anonymize(ctx context.Context, event Event) error {
	userID := ""
	if event.Aggregate.ID != nil {
		userID = *event.Aggregate.ID
	}
	event.ActorID = nil
	event.Aggregate.ID = nil
	result, err := s.store.Anonymize(ctx, userID, event)
	if err != nil {
		return fmt.Errorf("anonymize analytics events for %s: %w", event.ID, err)
	}
	if result.Updated > 0 {
		s.observer.Anonymized(result.Updated)
	}
	if result.Duplicate {
		s.observer.EventStored(event.Type, ResultDuplicate)
		s.observer.Duplicate()
		return nil
	}
	s.observer.EventStored(event.Type, ResultStored)
	return nil
}

func validateEnvelope(envelope events.Envelope) error {
	if err := idgen.Validate(envelope.ID); err != nil {
		return fmt.Errorf("%w: envelope id: %w", ErrInvalidEvent, err)
	}
	if envelope.Type == "" {
		return fmt.Errorf("%w: empty type", ErrInvalidEvent)
	}
	if envelope.Version <= 0 {
		return fmt.Errorf("%w: version", ErrInvalidEvent)
	}
	if envelope.OccurredAt.IsZero() {
		return fmt.Errorf("%w: occurred_at", ErrInvalidEvent)
	}
	if err := idgen.Validate(envelope.Aggregate.ID); err != nil {
		return fmt.Errorf("%w: aggregate id: %w", ErrInvalidEvent, err)
	}
	return nil
}

func knownType(eventType string) bool {
	switch eventType {
	case TypeGenerationAccepted, TypeGenerationSucceeded, TypeGenerationFailed, TypeQuotaExhausted, TypeUserDeleted:
		return true
	default:
		return false
	}
}
