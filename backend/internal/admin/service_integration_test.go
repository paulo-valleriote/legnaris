package admin_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"legnaris/backend/internal/admin"
	"legnaris/backend/internal/billing"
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

type failingAudit struct {
	err error
}

func (f failingAudit) Insert(context.Context, admin.AuditEntry) error {
	return f.err
}

func TestAdminService_QuotaResetIntegration(t *testing.T) {
	ctx := context.Background()
	client := dbtest.Client(t)
	mdb := dbtest.Adopt(t, client, dbtest.NewDatabaseName(t))
	require.NoError(t, db.EnsureIndexes(ctx, mdb))

	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	accounts := user.NewRepository(mdb, logger.NewLogger(slog.LevelError))
	account := &user.User{ID: targetID, Email: "target@example.com", Username: "target", Plan: plan.IDPaid, CreatedAt: now}
	require.NoError(t, accounts.Create(ctx, account))

	quotaStore := quota.NewMongoStore(mdb)
	quotaService := quota.NewService(quotaStore, func() time.Time { return now })
	for range 3 {
		_, err := quotaService.ReserveDaily(ctx, targetID, now)
		require.NoError(t, err)
	}
	auditStore := admin.NewMongoAuditStore(mdb)
	service := admin.NewService(accounts, billing.NewMongoStore(mdb), quotaService, quotaService, auditStore, nil, nil, nil,
		db.NewTransactor(client, nil),
		admin.WithNow(func() time.Time { return now }),
	)

	t.Run("Happy path: reset deletes today's counter and writes the audit row", func(t *testing.T) {
		result, err := service.ResetQuota(ctx, admin.ResetQuotaCommand{
			ActorUserID: adminID, TargetUserID: targetID, Reason: "support ticket", RequestID: "req-1", ClientIP: "203.0.113.9",
		})
		require.NoError(t, err)
		assert.Equal(t, admin.ResetQuotaResult{Status: "reset"}, result)

		status, err := quotaService.DailyStatus(ctx, targetID)
		require.NoError(t, err)
		assert.Zero(t, status.Used)

		var entry admin.AuditEntry
		require.NoError(t, mdb.Collection("admin_audit").FindOne(ctx, bson.M{"action": admin.ActionQuotaReset}).Decode(&entry))
		assert.Equal(t, adminID, entry.ActorUserID)
		assert.Equal(t, targetID, entry.TargetUserID)
		assert.Equal(t, "support ticket", entry.Reason)
		assert.Equal(t, "req-1", entry.RequestID)
	})

	t.Run("Edge: a second reset is idempotent and audits again", func(t *testing.T) {
		_, err := service.ResetQuota(ctx, admin.ResetQuotaCommand{ActorUserID: adminID, TargetUserID: targetID, Reason: "repeat"})
		require.NoError(t, err)

		count, err := mdb.Collection("admin_audit").CountDocuments(ctx, bson.M{"action": admin.ActionQuotaReset})
		require.NoError(t, err)
		assert.EqualValues(t, 2, count)
	})

	t.Run("Error: an audit failure rolls the quota reset back", func(t *testing.T) {
		for range 2 {
			_, err := quotaService.ReserveDaily(ctx, targetID, now)
			require.NoError(t, err)
		}
		failing := admin.NewService(accounts, billing.NewMongoStore(mdb), quotaService, quotaService,
			failingAudit{err: errors.New("audit down")}, nil, nil, nil, db.NewTransactor(client, nil),
			admin.WithNow(func() time.Time { return now }),
		)

		_, err := failing.ResetQuota(ctx, admin.ResetQuotaCommand{ActorUserID: adminID, TargetUserID: targetID, Reason: "rollback"})
		require.Error(t, err)

		status, err := quotaService.DailyStatus(ctx, targetID)
		require.NoError(t, err)
		assert.Equal(t, 2, status.Used)
		count, err := mdb.Collection("admin_audit").CountDocuments(ctx, bson.M{"reason": "rollback"})
		require.NoError(t, err)
		assert.Zero(t, count)
	})
}
