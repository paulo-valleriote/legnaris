package sheet_test

import (
	"context"
	"log/slog"
	"testing"

	"legnaris/backend/internal/events"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sheet"
	"legnaris/backend/internal/sheet/mocks"
	"legnaris/backend/internal/sheet/template"
	templatemocks "legnaris/backend/internal/sheet/template/mocks"
	"legnaris/backend/shared/logger"
	"legnaris/backend/shared/maputils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestService_CreateBlankCharacterStartsFull(t *testing.T) {
	tmpl, dags := fifthAcceptTemplate(t, "fifth_character_v1", template.StateActive)
	templates := templatemocks.NewMockService(t)
	templates.EXPECT().FetchTemplate(mock.Anything, &template.FetchTemplateByIDCommand{ID: "fifth_character_v1"}).Return(&tmpl, nil).Once()
	repo := mocks.NewMockRepository(t)
	repo.EXPECT().ReserveSlot(mock.Anything, ownerUserID, plan.KindCharacter, mock.Anything).Return(nil).Once()
	repo.EXPECT().Create(mock.Anything, mock.MatchedBy(func(created *sheet.Sheet) bool {
		hp, _ := maputils.Get(created.Data, []string{"combat", "hp"})
		group, _ := hp.(map[string]any)
		return group != nil && group["current"] == group["max"]
	})).Return(nil).Once()
	svc := sheet.NewService(repo, templates, dags, logger.NewLogger(slog.LevelError), events.NoOp{},
		sheet.WithPlanLimits(planFor(t, ownerUserID, plan.Free), runInline(t)),
	)
	_, err := svc.Create(context.Background(), sheet.CreateSheetCommand{TemplateID: "fifth_character_v1", Kind: "character", SheetName: "Bran", OwnerID: ownerUserID})
	require.NoError(t, err)
}

func TestService_CreateBlankStatBlockStartsFull(t *testing.T) {
	tmpl, dags := fifthAcceptTemplate(t, "fifth_stat_block_v1", template.StateActive)
	templates := templatemocks.NewMockService(t)
	templates.EXPECT().FetchTemplate(mock.Anything, &template.FetchTemplateByIDCommand{ID: "fifth_stat_block_v1"}).Return(&tmpl, nil).Once()
	repo := mocks.NewMockRepository(t)
	repo.EXPECT().ReserveSlot(mock.Anything, ownerUserID, plan.KindNPC, mock.Anything).Return(nil).Once()
	repo.EXPECT().Create(mock.Anything, mock.MatchedBy(func(created *sheet.Sheet) bool {
		hp, _ := maputils.Get(created.Data, []string{"hitPoints"})
		group, _ := hp.(map[string]any)
		return group != nil && group["current"] == group["maximum"]
	})).Return(nil).Once()
	svc := sheet.NewService(repo, templates, dags, logger.NewLogger(slog.LevelError), events.NoOp{},
		sheet.WithPlanLimits(planFor(t, ownerUserID, plan.Free), runInline(t)),
	)
	_, err := svc.Create(context.Background(), sheet.CreateSheetCommand{TemplateID: "fifth_stat_block_v1", Kind: "npc", SheetName: "Brom", OwnerID: ownerUserID})
	require.NoError(t, err)
}

func TestService_PartialUpdateFollowsOrPreservesHitPoints(t *testing.T) {
	tests := []struct {
		name     string
		full     bool
		level    float64
		wantFull bool
	}{
		{name: "Happy path: a full sheet follows a higher maximum", full: true, level: 6, wantFull: true},
		{name: "Happy path: a damaged sheet keeps its current value", full: false, level: 6, wantFull: false},
		{name: "Happy path: a full sheet follows a lower maximum", full: true, level: 4, wantFull: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tmpl, dags := fifthAcceptTemplate(t, "fifth_character_v1", template.StateActive)
			dag := dags["fifth_character_v1"]
			data := fifthSpentCharacterData(t, tmpl, dag)
			if tc.full {
				max, _ := maputils.Get(data, []string{"combat", "hp", "max"})
				number, _ := maputils.ToFloat64(max)
				hp, _ := maputils.Get(data, []string{"combat", "hp"})
				hp.(map[string]any)["current"] = number
			}
			stored := &sheet.Sheet{ID: "01900000-0000-7000-8000-0000000000aa", OwnerID: ownerUserID, TemplateID: "fifth_character_v1", Kind: plan.KindCharacter, Version: 1, Data: data}
			repo := mocks.NewMockRepository(t)
			repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
			var updated map[string]any
			repo.EXPECT().PartialUpdate(mock.Anything, stored.ID, mock.Anything, int64(1), mock.Anything).RunAndReturn(func(_ context.Context, _, _ string, _ int64, updates map[string]any) (int64, error) {
				updated, _ = updates["data"].(map[string]any)
				return 2, nil
			}).Once()
			svc := sheet.NewService(repo, nil, dags, logger.NewLogger(slog.LevelError), events.NoOp{},
				sheet.WithPlanLimits(planFor(t, ownerUserID, plan.Free), runInline(t)),
			)
			_, err := svc.PartialUpdate(context.Background(), sheet.PartialUpdateSheetCommand{
				SheetID: stored.ID, OwnerID: ownerUserID,
				Data: map[string]any{"identity": map[string]any{"level": tc.level}},
			})
			require.NoError(t, err)
			require.NotNil(t, updated)
			current, _ := maputils.Get(updated, []string{"combat", "hp", "current"})
			maximum, _ := maputils.Get(updated, []string{"combat", "hp", "max"})
			currentNumber, _ := maputils.ToFloat64(current)
			maximumNumber, _ := maputils.ToFloat64(maximum)
			if tc.wantFull {
				assert.InDelta(t, maximumNumber, currentNumber, 0)
			} else {
				assert.InDelta(t, 4.0, currentNumber, 0)
			}
		})
	}
}

func TestService_CreateWithValuesPresetStartsFull(t *testing.T) {
	tmpl, dags := fifthAcceptTemplate(t, "fifth_character_v1", template.StateActive)
	templates := templatemocks.NewMockService(t)
	templates.EXPECT().FetchTemplate(mock.Anything, &template.FetchTemplateByIDCommand{ID: "fifth_character_v1"}).Return(&tmpl, nil).Once()
	repo := mocks.NewMockRepository(t)
	repo.EXPECT().ReserveSlot(mock.Anything, ownerUserID, plan.KindCharacter, mock.Anything).Return(nil).Once()
	repo.EXPECT().Create(mock.Anything, mock.MatchedBy(func(created *sheet.Sheet) bool {
		hp, _ := maputils.Get(created.Data, []string{"combat", "hp"})
		group, _ := hp.(map[string]any)
		return group != nil && group["current"] == group["max"]
	})).Return(nil).Once()
	svc := sheet.NewService(repo, templates, dags, logger.NewLogger(slog.LevelError), events.NoOp{},
		sheet.WithPlanLimits(planFor(t, ownerUserID, plan.Free), runInline(t)),
	)
	_, err := svc.CreateWithValues(context.Background(), sheet.CreateWithValuesCommand{
		TemplateID: "fifth_character_v1", Kind: "character", SheetName: "Bran", OwnerID: ownerUserID,
		Values: map[string]any{
			"identity":  map[string]any{"level": 3.0},
			"abilities": map[string]any{"constitution": map[string]any{"score": 16.0}},
			"combat":    map[string]any{"hp": map[string]any{"base": 10.0, "perLevel": 6.0, "current": 0.0}},
		},
	}, nil)
	require.NoError(t, err)
}

func TestService_PartialUpdateKeepsExplicitHitPointDamage(t *testing.T) {
	for _, tc := range []struct {
		name    string
		current float64
	}{
		{name: "Happy path: a full sheet takes damage", current: 5},
		{name: "Happy path: a full sheet reaches zero", current: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tmpl, dags := fifthAcceptTemplate(t, "fifth_character_v1", template.StateActive)
			dag := dags["fifth_character_v1"]
			data := fifthSpentCharacterData(t, tmpl, dag)
			max, _ := maputils.Get(data, []string{"combat", "hp", "max"})
			maximum, _ := maputils.ToFloat64(max)
			hp, _ := maputils.Get(data, []string{"combat", "hp"})
			hp.(map[string]any)["current"] = maximum
			stored := &sheet.Sheet{ID: "01900000-0000-7000-8000-0000000000ab", OwnerID: ownerUserID, TemplateID: "fifth_character_v1", Kind: plan.KindCharacter, Version: 1, Data: data}
			repo := mocks.NewMockRepository(t)
			repo.EXPECT().FetchByID(mock.Anything, stored.ID).Return(stored, nil).Once()
			var updated map[string]any
			repo.EXPECT().PartialUpdate(mock.Anything, stored.ID, mock.Anything, int64(1), mock.Anything).RunAndReturn(func(_ context.Context, _, _ string, _ int64, updates map[string]any) (int64, error) {
				updated, _ = updates["data"].(map[string]any)
				return 2, nil
			}).Once()
			svc := sheet.NewService(repo, nil, dags, logger.NewLogger(slog.LevelError), events.NoOp{},
				sheet.WithPlanLimits(planFor(t, ownerUserID, plan.Free), runInline(t)),
			)
			_, err := svc.PartialUpdate(context.Background(), sheet.PartialUpdateSheetCommand{
				SheetID: stored.ID, OwnerID: ownerUserID,
				Data: map[string]any{"combat": map[string]any{"hp": map[string]any{"current": tc.current}}},
			})
			require.NoError(t, err)
			require.NotNil(t, updated)
			current, _ := maputils.Get(updated, []string{"combat", "hp", "current"})
			newMax, _ := maputils.Get(updated, []string{"combat", "hp", "max"})
			currentNumber, _ := maputils.ToFloat64(current)
			newMaxNumber, _ := maputils.ToFloat64(newMax)
			assert.InDelta(t, tc.current, currentNumber, 0)
			assert.InDelta(t, maximum, newMaxNumber, 0)
		})
	}
}
