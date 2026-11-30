package admin_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"legnaris/backend/internal/admin"
	"legnaris/backend/internal/billing"
	"legnaris/backend/internal/events/outbox"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/quota"
	"legnaris/backend/internal/user"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/db/dbtest"
	"legnaris/backend/shared/logger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestAdminService_CompGrantIntegration(t *testing.T) {
	ctx := context.Background()
	client := dbtest.Client(t)
	mdb := dbtest.Adopt(t, client, dbtest.NewDatabaseName(t))
	require.NoError(t, db.EnsureIndexes(ctx, mdb))

	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	accounts := user.NewRepository(mdb, logger.NewLogger(slog.LevelError))
	account := &user.User{ID: targetID, Email: "comp@example.com", Username: "comp", Plan: plan.IDFree, CreatedAt: now}
	require.NoError(t, accounts.Create(ctx, account))

	billingStore := billing.NewMongoStore(mdb)
	quotaService := quota.NewService(quota.NewMongoStore(mdb), func() time.Time { return now })
	tx := db.NewTransactor(client, nil)
	planSync := billing.NewPlanSync(billing.PlanSyncDeps{
		Ledger: billingStore,
		Outbox: outbox.NewRepository(mdb, logger.NewLogger(slog.LevelError)),
		Tx:     tx,
	})
	service := admin.NewService(accounts, billingStore, quotaService, quotaService,
		admin.NewMongoAuditStore(mdb), billingStore, planSync, billingStore, tx,
		admin.WithNow(func() time.Time { return now }),
	)

	t.Run("Happy path: a grant inserts the comp, syncs the plan and writes the audit and outbox", func(t *testing.T) {
		expiresAt := now.Add(30 * 24 * time.Hour)
		result, err := service.GrantComp(ctx, admin.GrantCompCommand{
			ActorUserID: adminID, TargetUserID: targetID, PlanID: plan.IDPaid, ExpiresAt: expiresAt, Reason: "support",
		})
		require.NoError(t, err)
		require.NotNil(t, result.Subscription)
		assert.Equal(t, billing.ProviderComp, result.Subscription.Provider)

		stored, err := accounts.FetchByID(ctx, targetID)
		require.NoError(t, err)
		assert.Equal(t, plan.IDPaid, stored.Plan)

		count, err := mdb.Collection("event_outbox").CountDocuments(ctx, bson.M{"event_type": "plan.changed"})
		require.NoError(t, err)
		assert.EqualValues(t, 1, count)
		count, err = mdb.Collection("admin_audit").CountDocuments(ctx, bson.M{"action": admin.ActionCompGrant})
		require.NoError(t, err)
		assert.EqualValues(t, 1, count)
	})

	t.Run("Happy path: a revoke cancels the comp and syncs the plan back to free", func(t *testing.T) {
		result, err := service.RevokeComp(ctx, admin.RevokeCompCommand{
			ActorUserID: adminID, TargetUserID: targetID, Reason: "abuse",
		})
		require.NoError(t, err)
		assert.Equal(t, "canceled", result.Status)

		stored, err := accounts.FetchByID(ctx, targetID)
		require.NoError(t, err)
		assert.Equal(t, plan.IDFree, stored.Plan)

		count, err := mdb.Collection("admin_audit").CountDocuments(ctx, bson.M{"action": admin.ActionCompRevoke})
		require.NoError(t, err)
		assert.EqualValues(t, 1, count)
	})
}
