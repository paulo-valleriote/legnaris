package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"legnaris/backend/internal/auth"
	"legnaris/backend/shared/apperr"
)

type fakeStepUpVerifier struct {
	err   error
	calls int
}

func (f *fakeStepUpVerifier) ConsumeStepUp(context.Context, string, string, string) error {
	f.calls++
	return f.err
}

func newStepUpEcho(controller *BillingController) *echo.Echo {
	e := echo.New()
	e.HTTPErrorHandler = HTTPErrorHandler
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Set(auth.UserIDContextKey, "01900000-0000-7000-8000-000000000001")
			return next(c)
		}
	})
	next := func(c *echo.Context) error { return c.NoContent(http.StatusNoContent) }
	e.POST("/billing/cancel", next, controller.stepUpGuard(auth.StepUpActionCancel))
	e.POST("/billing/refund", next, controller.stepUpGuard(auth.StepUpActionRefund))
	return e
}

func TestBillingStepUpGuard(t *testing.T) {
	tests := []struct {
		name     string
		enabled  bool
		verifier *fakeStepUpVerifier
		header   string
		status   int
		code     apperr.Code
	}{
		{name: "Happy path: a consumed grant lets the action through", enabled: true, verifier: &fakeStepUpVerifier{}, header: "live", status: http.StatusNoContent},
		{name: "Error: a missing grant is required", enabled: true, verifier: &fakeStepUpVerifier{err: apperr.NewError(apperr.CodeStepUpRequired, auth.MsgStepUpRequired, nil)}, status: http.StatusForbidden, code: apperr.CodeStepUpRequired},
		{name: "Error: a forged grant is invalid", enabled: true, verifier: &fakeStepUpVerifier{err: apperr.NewError(apperr.CodeStepUpInvalid, auth.MsgStepUpInvalid, nil)}, header: "bad", status: http.StatusForbidden, code: apperr.CodeStepUpInvalid},
		{name: "Edge: the disabled flag lets the action through without a grant", enabled: false, status: http.StatusNoContent},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			controller := (&BillingController{}).WithStepUp(tc.verifier, tc.enabled, nil)
			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/billing/cancel", nil)
			if tc.header != "" {
				req.Header.Set(auth.StepUpHeader, tc.header)
			}
			newStepUpEcho(controller).ServeHTTP(rec, req)
			require.Equal(t, tc.status, rec.Code, rec.Body.String())
			if tc.code != "" {
				assert.Contains(t, rec.Body.String(), string(tc.code))
			}
		})
	}
}
