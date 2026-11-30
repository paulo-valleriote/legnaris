package generation

import (
	"legnaris/backend/internal/events"
)

const (
	EventAccepted       = "generation.accepted"
	EventSucceeded      = "generation.succeeded"
	EventFailed         = "generation.failed"
	EventQuotaExhausted = "quota.exhausted"
)

const (
	aggregateTypeGeneration = "generation"
	aggregateTypeQuota      = "quota"
	quotaKindGenerationDay  = "generation_daily"
	dayLayout               = "2006-01-02"
)

const noVersion = 0

type acceptedEventData struct {
	GenerationID string `json:"generation_id"`
	TemplateID   string `json:"template_id"`
	Kind         string `json:"kind"`
	SheetID      string `json:"sheet_id"`
}

type succeededEventData struct {
	GenerationID string `json:"generation_id"`
	TemplateID   string `json:"template_id"`
	Kind         string `json:"kind"`
	Attempts     int    `json:"attempts"`
	LatencyMS    int64  `json:"latency_ms"`
}

type failedEventData struct {
	GenerationID string `json:"generation_id"`
	TemplateID   string `json:"template_id"`
	Kind         string `json:"kind"`
	Attempts     int    `json:"attempts"`
	LatencyMS    *int64 `json:"latency_ms,omitempty"`
	ErrorCode    string `json:"error_code"`
}

type quotaExhaustedEventData struct {
	QuotaKind string `json:"quota_kind"`
	Day       string `json:"day"`
}

func eventPublisher(publisher events.Publisher) events.Publisher {
	if publisher == nil {
		return events.NoOp{}
	}
	return publisher
}

func publishGenerationEvent(publisher events.Publisher, eventType, userID, generationID string, data any) {
	actor := userID
	eventPublisher(publisher).Publish(events.Event{
		Type:             eventType,
		ActorID:          &actor,
		AggregateType:    aggregateTypeGeneration,
		AggregateID:      generationID,
		AggregateVersion: noVersion,
		Data:             data,
	})
}

func publishQuotaExhaustedEvent(publisher events.Publisher, userID string, day string) {
	actor := userID
	eventPublisher(publisher).Publish(events.Event{
		Type:             EventQuotaExhausted,
		ActorID:          &actor,
		AggregateType:    aggregateTypeQuota,
		AggregateID:      userID,
		AggregateVersion: noVersion,
		Data: quotaExhaustedEventData{
			QuotaKind: quotaKindGenerationDay,
			Day:       day,
		},
	})
}

func publishAccepted(publisher events.Publisher, doc Document, sheetID string) {
	publishGenerationEvent(publisher, EventAccepted, doc.UserID, doc.ID, acceptedEventData{
		GenerationID: doc.ID,
		TemplateID:   doc.TemplateID,
		Kind:         documentKind(doc.Kind),
		SheetID:      sheetID,
	})
}

func publishSucceeded(publisher events.Publisher, doc Document, latencyMS int64) {
	publishGenerationEvent(publisher, EventSucceeded, doc.UserID, doc.ID, succeededEventData{
		GenerationID: doc.ID,
		TemplateID:   doc.TemplateID,
		Kind:         documentKind(doc.Kind),
		Attempts:     doc.Attempts,
		LatencyMS:    latencyMS,
	})
}

func publishFailed(publisher events.Publisher, doc Document, errorCode string, latencyMS *int64) {
	publishGenerationEvent(publisher, EventFailed, doc.UserID, doc.ID, failedEventData{
		GenerationID: doc.ID,
		TemplateID:   doc.TemplateID,
		Kind:         documentKind(doc.Kind),
		Attempts:     doc.Attempts,
		LatencyMS:    latencyMS,
		ErrorCode:    errorCode,
	})
}

func latencyPointer(latencyMS int64) *int64 {
	return &latencyMS
}
