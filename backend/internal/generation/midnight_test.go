package generation_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/quota"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/logger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type midnightQuotaStore struct {
	day      string
	reserved bool
}

func (s *midnightQuotaStore) ReserveDaily(_ context.Context, _ string, dayUTC string, _ time.Time) (bool, error) {
	s.day = dayUTC
	return s.reserved, nil
}

func (s *midnightQuotaStore) RefundDaily(context.Context, string, string) error { return nil }

func (s *midnightQuotaStore) FetchDaily(context.Context, string, string) (int, error) { return 0, nil }

func (s *midnightQuotaStore) DeleteDaily(context.Context, string, string) error { return nil }

func TestCreate_CapQuotaAndEventUseTheRequestDayAtMidnight(t *testing.T) {
	requestNow := time.Date(2026, 11, 14, 23, 59, 59, 999_000_000, time.UTC)
	quotaNow := time.Date(2026, 11, 15, 0, 0, 0, 1_000_000, time.UTC)
	quotaStore := &midnightQuotaStore{}
	quotaService := quota.NewService(quotaStore, func() time.Time { return quotaNow })

	f := newFixture(t, defaultCfg())
	f.svc = generation.NewService(defaultCfg(), generation.Deps{
		Store:     f.store,
		Publisher: f.publisher,
		Events:    f.events,
		Consent:   f.consent,
		Sheets:    f.sheets,
		Plans:     f.plans,
		Templates: f.templates,
		Quota:     quotaService,
		Tx:        f.tx,
		Observer:  f.observer,
		Logger:    logger.NewLogger(slog.LevelError),
	}, func() time.Time { return requestNow })

	gatesPass(f, plan.KindCharacter)
	f.plans.EXPECT().PlanOf(mock.Anything, userID).Return(plan.Paid, nil).Once()
	f.runInline()

	var capDay string
	f.store.EXPECT().ReserveCap(mock.Anything, mock.Anything, 10, mock.Anything).
		Run(func(_ context.Context, day string, _ int, _ time.Time) { capDay = day }).
		Return(1, true, nil).Once()
	f.observer.EXPECT().GenerationCapUsage(1, 10).Once()

	_, err := f.svc.Create(context.Background(), generation.CreateCommand{
		UserID: userID, TemplateID: templateID, Kind: "character", Concept: validText,
	})
	requireCode(t, err, apperr.CodeQuotaExceeded, 429)

	assert.Equal(t, "2026-11-14", capDay)
	assert.Equal(t, "2026-11-14", quotaStore.day)

	seen := f.events.all()
	require.Len(t, seen, 1)
	assert.Equal(t, map[string]any{
		"quota_kind": "generation_daily",
		"day":        "2026-11-14",
	}, eventData(t, seen[0]))
}
