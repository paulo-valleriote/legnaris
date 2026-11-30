package billing_test

import (
	"testing"
	"time"

	"legnaris/backend/internal/billing"

	"github.com/stretchr/testify/assert"
)

func TestRefundDenial_CompAndOverride(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	paidAt := now.Add(-30 * 24 * time.Hour)
	oldPaidAt := now.Add(-60 * 24 * time.Hour)

	t.Run("Error: a comp is not refundable", func(t *testing.T) {
		sub := billing.Subscription{Provider: billing.ProviderComp, Status: billing.StatusActive, FirstPaidAt: &paidAt}
		assert.Equal(t, billing.ReasonCompNotRefundable, billing.RefundDenial(sub, now, true))
	})

	t.Run("Edge: an override skips the window", func(t *testing.T) {
		sub := billing.Subscription{Provider: "stripe", Status: billing.StatusActive, FirstPaidAt: &oldPaidAt}
		assert.Equal(t, billing.ReasonWindowExpired, billing.RefundDenial(sub, now, false))
		assert.Empty(t, billing.RefundDenial(sub, now, true))
	})

	t.Run("Error: an override does not skip a used refund", func(t *testing.T) {
		sub := billing.Subscription{Provider: "stripe", Status: billing.StatusActive, FirstPaidAt: &oldPaidAt, RefundUsedAt: &paidAt}
		assert.Equal(t, billing.ReasonAlreadyUsed, billing.RefundDenial(sub, now, true))
	})
}
