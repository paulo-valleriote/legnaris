package app_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"legnaris/backend/internal/app"
	"legnaris/backend/internal/billing"
	"legnaris/backend/internal/billing/billingtest"
	eventsoutbox "legnaris/backend/internal/events/outbox"
	"legnaris/backend/internal/plan"
	"legnaris/backend/internal/sweeper"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/idgen"
	"legnaris/backend/shared/logger"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_BillingLifecycle(t *testing.T) {
	h, mdb := newIntegrationRouter(t)
	_, userID := newAuthUser(t, h, mdb, "billing-lifecycle@example.com", "billing-lifecycle")

	store := billing.NewMongoStore(mdb)
	provider := billingtest.NewProvider()
	service := billingService(store, provider)
	engine := billingEngine(t, service, userID)

	checkout := postCheckout(t, engine)
	require.Equal(t, http.StatusOK, checkout.Code, checkout.Body.String())

	provider.SetSubscription(billing.ProviderSubscription{
		ID:               "sub_billing_e2e",
		CustomerID:       "cus_billing_e2e",
		Status:           billing.StatusActive,
		StartedAt:        billingNow.Add(-24 * time.Hour),
		CurrentPeriodEnd: billingNow.Add(30 * 24 * time.Hour),
	})

	notification := billing.Notification{
		ID:                     "evt_billing_e2e",
		Kind:                   billing.KindSubscriptionChanged,
		UserID:                 userID,
		ProviderSubscriptionID: "sub_billing_e2e",
		ProviderCustomerID:     "cus_billing_e2e",
	}
	payload, err := json.Marshal(notification)
	require.NoError(t, err)

	inbox := billing.NewInbox(provider, store, func() time.Time { return billingNow })
	webhookEngine := echo.New()
	webhookEngine.HTTPErrorHandler = app.HTTPErrorHandler
	webhookEngine.POST("/billing/webhook", app.NewBillingWebhookController(inbox).Receive)

	webhook := postWebhook(t, webhookEngine, payload, billingtest.ValidSignature)
	require.Equal(t, http.StatusOK, webhook.Code, webhook.Body.String())

	ctx := context.Background()
	events, err := store.ClaimEvents(ctx, "billing-e2e", billingNow, time.Minute, 1)
	require.NoError(t, err)
	require.Len(t, events, 1)
	require.Equal(t, billing.KindSubscriptionChanged, events[0].Kind)

	consumer := billing.NewConsumer(billing.ConsumerDeps{
		Provider: provider,
		Ledger:   store,
		Tx:       db.NewTransactor(mdb.Client(), nil),
		Outbox:   eventsoutbox.NewRepository(mdb, logger.NewLogger(slog.LevelError)),
		Now:      func() time.Time { return billingNow },
	})
	require.NoError(t, consumer.Handle(ctx, sweeper.Job[billing.Event]{ID: events[0].ID, Payload: events[0]}, billingNow))

	live, found, err := store.FindLive(ctx, userID)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, billing.StatusActive, live.Status)
	assert.Equal(t, plan.IDPaid, live.PlanID)

	cancel := postBilling(t, engine, "/billing/cancel")
	require.Equal(t, http.StatusAccepted, cancel.Code, cancel.Body.String())
	assert.Contains(t, provider.CancelsScheduled(), "sub_billing_e2e")

	refund := postRefund(t, engine)
	require.Equal(t, http.StatusAccepted, refund.Code, refund.Body.String())

	refunded, found, err := store.FindLive(ctx, userID)
	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, billing.RefundRequested, refunded.RefundState)

	_, secondUserID := newAuthUser(t, h, mdb, "billing-old@example.com", "billing-old")
	oldPaid := billingNow.Add(-8 * 24 * time.Hour)
	oldSubscriptionID, err := idgen.New()
	require.NoError(t, err)
	require.NoError(t, store.InsertSubscription(ctx, billing.Subscription{
		ID:          oldSubscriptionID,
		UserID:      secondUserID,
		PlanID:      plan.IDPaid,
		Provider:    billing.ProviderStripe,
		Status:      billing.StatusActive,
		FirstPaidAt: &oldPaid,
		CreatedAt:   billingNow,
		UpdatedAt:   billingNow,
	}))

	oldEngine := billingEngine(t, service, secondUserID)
	oldRefund := postRefund(t, oldEngine)
	require.Equal(t, http.StatusConflict, oldRefund.Code, oldRefund.Body.String())
	assert.Contains(t, oldRefund.Body.String(), "REFUND_NOT_ELIGIBLE")
	assert.Contains(t, oldRefund.Body.String(), billing.ReasonWindowExpired)
}
