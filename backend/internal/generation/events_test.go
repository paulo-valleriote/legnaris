package generation_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"legnaris/backend/internal/events"
	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sweeper"
	"legnaris/backend/shared/apperr"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type capturedEvents struct {
	mu   sync.Mutex
	seen []events.Event
}

func (c *capturedEvents) Publish(ev events.Event) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.seen = append(c.seen, ev)
}

func (c *capturedEvents) all() []events.Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]events.Event(nil), c.seen...)
}

func eventData(t *testing.T, ev events.Event) map[string]any {
	t.Helper()
	raw, err := json.Marshal(ev.Data)
	require.NoError(t, err)
	var data map[string]any
	require.NoError(t, json.Unmarshal(raw, &data))
	return data
}

func assertGenerationAggregate(t *testing.T, ev events.Event, userID, generationID string) {
	t.Helper()
	require.NotNil(t, ev.ActorID)
	assert.Equal(t, userID, *ev.ActorID)
	assert.Equal(t, "generation", ev.AggregateType)
	assert.Equal(t, generationID, ev.AggregateID)
	assert.Equal(t, int64(0), ev.AggregateVersion, "0 means the document has no version counter")
}

func assertAcceptedEvent(t *testing.T, ev events.Event, generationID, templateID, kind, sheetID string) {
	t.Helper()
	assert.Equal(t, "generation.accepted", ev.Type)
	assertGenerationAggregate(t, ev, userID, generationID)
	assert.Equal(t, map[string]any{
		"generation_id": generationID,
		"template_id":   templateID,
		"kind":          kind,
		"sheet_id":      sheetID,
	}, eventData(t, ev))
}

func TestCreate_QuotaExhaustedEvent(t *testing.T) {
	t.Run("Happy path: the quota day wins at the UTC turn", func(t *testing.T) {
		f := newFixture(t, defaultCfg())
		gatesPass(f, plan.KindCharacter)
		f.runInline()
		f.store.EXPECT().ReserveCap(mock.Anything, mock.Anything, 10, mock.Anything).Return(1, true, nil).Once()
		f.observer.EXPECT().GenerationCapUsage(1, 10).Once()
		f.plans.EXPECT().PlanOf(mock.Anything, userID).Return(plan.Paid, nil).Once()
		f.quota.EXPECT().ReserveDaily(mock.Anything, userID, mock.Anything).
			Return("2026-11-15", apperr.NewError(apperr.CodeQuotaExceeded, "quota exceeded", nil)).Once()

		_, err := f.svc.Create(context.Background(), generation.CreateCommand{
			UserID: userID, TemplateID: templateID, Kind: "character", Concept: validText,
		})
		requireCode(t, err, apperr.CodeQuotaExceeded, 429)

		seen := f.events.all()
		require.Len(t, seen, 1)
		ev := seen[0]
		assert.Equal(t, "quota.exhausted", ev.Type)
		require.NotNil(t, ev.ActorID)
		assert.Equal(t, userID, *ev.ActorID)
		assert.Equal(t, "quota", ev.AggregateType)
		assert.Equal(t, userID, ev.AggregateID, "the quota aggregate is the user")
		assert.Equal(t, int64(0), ev.AggregateVersion)
		assert.Equal(t, map[string]any{
			"quota_kind": "generation_daily",
			"day":        "2026-11-15",
		}, eventData(t, ev))
	})

	t.Run("Edge: an empty quota day falls back to the request day", func(t *testing.T) {
		f := newFixture(t, defaultCfg())
		gatesPass(f, plan.KindCharacter)
		f.runInline()
		f.store.EXPECT().ReserveCap(mock.Anything, mock.Anything, 10, mock.Anything).Return(1, true, nil).Once()
		f.observer.EXPECT().GenerationCapUsage(1, 10).Once()
		f.plans.EXPECT().PlanOf(mock.Anything, userID).Return(plan.Paid, nil).Once()
		f.quota.EXPECT().ReserveDaily(mock.Anything, userID, mock.Anything).
			Return("", apperr.NewError(apperr.CodeQuotaExceeded, "quota exceeded", nil)).Once()

		_, err := f.svc.Create(context.Background(), generation.CreateCommand{
			UserID: userID, TemplateID: templateID, Kind: "character", Concept: validText,
		})
		requireCode(t, err, apperr.CodeQuotaExceeded, 429)

		seen := f.events.all()
		require.Len(t, seen, 1)
		assert.Equal(t, map[string]any{
			"quota_kind": "generation_daily",
			"day":        "2026-11-14",
		}, eventData(t, seen[0]))
	})

	t.Run("Edge: the global generation cap emits no quota.exhausted", func(t *testing.T) {
		f := newFixture(t, defaultCfg())
		gatesPass(f, plan.KindCharacter)
		f.runInline()
		f.store.EXPECT().ReserveCap(mock.Anything, mock.Anything, 10, mock.Anything).Return(10, false, nil).Once()
		f.observer.EXPECT().GenerationCapUsage(10, 10).Once()
		f.plans.EXPECT().PlanOf(mock.Anything, userID).Return(plan.Paid, nil).Once()

		_, err := f.svc.Create(context.Background(), generation.CreateCommand{
			UserID: userID, TemplateID: templateID, Kind: "character", Concept: validText,
		})
		requireCode(t, err, apperr.CodeGenerationCapReached, 503)
		assert.Empty(t, f.events.all())
	})

	t.Run("Edge: the per-kind Sheet limit emits no quota.exhausted", func(t *testing.T) {
		f := newFixture(t, defaultCfg())
		f.allowTemplate(plan.KindCharacter)
		f.consent.EXPECT().Gate(mock.Anything, userID).Return(nil).Once()
		f.plans.EXPECT().PlanOf(mock.Anything, userID).Return(plan.Paid, nil).Once()
		f.sheets.EXPECT().CheckSheetLimit(mock.Anything, userID, plan.KindCharacter).
			Return(sheet.LimitStatus{Kind: plan.KindCharacter, Used: 1, Limit: 1}, nil).Once()

		_, err := f.svc.Create(context.Background(), generation.CreateCommand{
			UserID: userID, TemplateID: templateID, Kind: "character", Concept: validText,
		})
		requireCode(t, err, apperr.CodeSheetLimitReached, 409)
		assert.Empty(t, f.events.all())
	})
}

func TestWorkerProcess_SucceededEvent(t *testing.T) {
	now := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	calls := 0
	clock := func() time.Time {
		calls++
		if calls == 1 {
			return now
		}
		return now.Add(1500 * time.Millisecond)
	}

	f := newWorkerFixtureWithNow(t, 5, clock)
	f.expectTemplate(t)
	doc := generation.Document{
		ID: jobID, UserID: userID, TemplateID: fixtureID, Kind: "npc",
		Status: generation.StatusRunning, Attempts: 3, Quota: dailyReservation,
	}
	f.jobs.EXPECT().ClaimQueued(mock.Anything, jobID, now, f.lease()).Return(doc, true, nil).Once()
	f.generateReturns(validOutput, nil)
	f.completeWith(true)

	require.NoError(t, f.worker.Process(context.Background(), jobID))

	seen := f.events.all()
	require.Len(t, seen, 1)
	ev := seen[0]
	assert.Equal(t, "generation.succeeded", ev.Type)
	assertGenerationAggregate(t, ev, userID, jobID)
	assert.Equal(t, map[string]any{
		"generation_id": jobID,
		"template_id":   fixtureID,
		"kind":          "npc",
		"attempts":      float64(3),
		"latency_ms":    float64(1500),
	}, eventData(t, ev))
}

func TestWorkerProcess_FailedEvent(t *testing.T) {
	t.Run("Happy path: a terminal provider failure emits generation.failed with the measured latency", func(t *testing.T) {
		now := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
		calls := 0
		clock := func() time.Time {
			calls++
			if calls == 1 {
				return now
			}
			return now.Add(250 * time.Millisecond)
		}

		f := newWorkerFixtureWithNow(t, 5, clock)
		f.expectTemplate(t)
		doc := generation.Document{
			ID: jobID, UserID: userID, TemplateID: fixtureID, Kind: "character",
			Status: generation.StatusRunning, Attempts: 2, Quota: dailyReservation,
		}
		f.jobs.EXPECT().ClaimQueued(mock.Anything, jobID, now, f.lease()).Return(doc, true, nil).Once()
		f.generateResponse(llm.Response{}, llm.ErrProviderUnavailable)
		f.expectTerminalTx(generation.ErrorCodeProviderUnavailable, true, dailyReservation)
		f.expectDailyRefund()

		require.NoError(t, f.worker.Process(context.Background(), jobID))

		seen := f.events.all()
		require.Len(t, seen, 1)
		ev := seen[0]
		assert.Equal(t, "generation.failed", ev.Type)
		assertGenerationAggregate(t, ev, userID, jobID)
		assert.Equal(t, map[string]any{
			"generation_id": jobID,
			"template_id":   fixtureID,
			"kind":          "character",
			"attempts":      float64(2),
			"latency_ms":    float64(250),
			"error_code":    generation.ErrorCodeProviderUnavailable,
		}, eventData(t, ev))
	})

	t.Run("Edge: a job already settled elsewhere emits no generation.failed", func(t *testing.T) {
		f := newWorkerFixture(t, 5)
		f.expectTemplate(t)
		f.expectClaim(dailyReservation)
		f.generateResponse(llm.Response{}, llm.ErrProviderUnavailable)
		f.expectTerminalTx(generation.ErrorCodeProviderUnavailable, false, dailyReservation)

		require.NoError(t, f.worker.Process(context.Background(), jobID))
		assert.Empty(t, f.events.all())
	})
}

func TestWorkerProcess_DiscardedSucceededEmitsNothing(t *testing.T) {
	f := newWorkerFixture(t, 5)
	f.expectTemplate(t)
	f.expectClaim(dailyReservation)
	f.generateReturns(validOutput, nil)
	f.completeWith(false)

	require.NoError(t, f.worker.Process(context.Background(), jobID))
	assert.Empty(t, f.events.all())
}

func TestWorkerProcess_RetryEmitsOnlySucceeded(t *testing.T) {
	f := newWorkerFixture(t, 5)
	f.expectTemplate(t)
	f.expectClaim(dailyReservation)
	f.client.EXPECT().Generate(mock.Anything, mock.Anything).
		Return(llm.Response{}, llm.ErrTransient).Once()
	f.client.EXPECT().Generate(mock.Anything, mock.Anything).
		Return(llm.Response{Output: json.RawMessage(validOutput)}, nil).Once()
	f.completeWith(true)

	require.NoError(t, f.worker.Process(context.Background(), jobID))

	seen := f.events.all()
	require.Len(t, seen, 1)
	assert.Equal(t, "generation.succeeded", seen[0].Type)
}

func TestReapQueue_FailedEventMeasuredByNoWorker(t *testing.T) {
	expired := generation.Document{
		ID: jobID, UserID: userID, TemplateID: fixtureID, Kind: "character", Attempts: 4,
		Status: generation.StatusRunning, Quota: generation.Reservation{Kind: generation.ReservationDaily, DayUTC: "2026-11-14"},
	}

	deps, store, quota := reapDeps(t)
	deps.Events = &capturedEvents{}
	store.EXPECT().ClaimExpired(mock.Anything, reapNow, sweeper.Lease, 10).Return([]generation.Document{expired}, nil).Once()
	store.EXPECT().FailExpired(mock.Anything, jobID, reapNow, generation.ErrorCodeLeaseExpired).
		Return(expired, true, nil).Once()
	quota.EXPECT().RefundDaily(mock.Anything, userID, "2026-11-14").Return(nil).Once()

	queue, err := generation.NewReapQueue(deps, 5, 10)
	require.NoError(t, err)
	runQueueOnce(t, queue, reapNow)

	seen := deps.Events.(*capturedEvents).all()
	require.Len(t, seen, 1)
	ev := seen[0]
	assert.Equal(t, "generation.failed", ev.Type)
	assertGenerationAggregate(t, ev, userID, jobID)
	data := eventData(t, ev)
	assert.Equal(t, generation.ErrorCodeLeaseExpired, data["error_code"])
	assert.NotContains(t, data, "latency_ms", "the reaper has no worker latency")
	assert.InDelta(t, float64(4), data["attempts"], 0)
}

func TestRepublishQueue_FailedEventMeasuredByNoWorker(t *testing.T) {
	now := time.Date(2026, 11, 14, 10, 0, 0, 0, time.UTC)
	doc := generation.Document{
		ID: jobID, UserID: userID, TemplateID: fixtureID, Kind: "character", PublishAttempts: 4,
		Status: generation.StatusQueued, Quota: generation.Reservation{Kind: generation.ReservationDaily, DayUTC: "2026-11-14"},
	}

	f := newRepublishFixture(t)
	f.store.EXPECT().ClaimUnpublished(mock.Anything, mock.Anything, now, sweeper.Lease, 25).Return([]generation.Document{doc}, nil).Once()
	f.store.EXPECT().OldestQueued(mock.Anything).Return(time.Time{}, false, nil).Maybe()
	f.publisher.EXPECT().Publish(mock.Anything, mock.Anything).Return(context.DeadlineExceeded).Once()
	f.runInlineTx()
	f.store.EXPECT().FailQueued(mock.Anything, jobID, generation.ErrorCodePublishFailed).Return(doc, true, nil).Once()
	f.quota.EXPECT().RefundDaily(mock.Anything, userID, "2026-11-14").Return(nil).Once()

	require.NoError(t, f.sweepOnce(t, 1, now))

	seen := f.events.all()
	require.Len(t, seen, 1)
	ev := seen[0]
	assert.Equal(t, "generation.failed", ev.Type)
	assertGenerationAggregate(t, ev, userID, jobID)
	data := eventData(t, ev)
	assert.Equal(t, generation.ErrorCodePublishFailed, data["error_code"])
	assert.NotContains(t, data, "latency_ms", "the republisher has no worker latency")
	assert.InDelta(t, float64(0), data["attempts"], 0, "the queued job never reached the worker; publish attempts are a different counter")
}
