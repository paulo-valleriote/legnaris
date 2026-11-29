package app_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"legnaris/backend/internal/app"
	"legnaris/backend/internal/auth"
	authmocks "legnaris/backend/internal/auth/mocks"
)

func newStepUpRouter(t *testing.T, svc auth.Service, enabled bool) *echo.Echo {
	t.Helper()
	e := echo.New()
	e.HTTPErrorHandler = app.HTTPErrorHandler
	e.Use(withOwner(campaignTestUserID))
	controller := app.NewAuthController(svc).WithStepUpEnabled(enabled)
	e.POST("/auth/step-up", controller.IssueStepUp)
	e.POST("/auth/step-up/verify", controller.VerifyStepUp)
	return e
}

func doStepUp(t *testing.T, e *echo.Echo, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec
}

func TestStepUpRoutes(t *testing.T) {
	t.Run("Edge: the disabled flag answers 404 before the service", func(t *testing.T) {
		svc := authmocks.NewMockService(t)
		rec := doStepUp(t, newStepUpRouter(t, svc, false), "/auth/step-up", `{"action":"billing_cancel"}`)
		require.Equal(t, http.StatusNotFound, rec.Code)
	})

	t.Run("Happy path: an issued challenge answers 202 with the masked email", func(t *testing.T) {
		svc := authmocks.NewMockService(t)
		svc.EXPECT().IssueStepUp(mock.Anything, campaignTestUserID, auth.StepUpActionCancel).
			Return(&auth.StepUpChallenge{ChallengeID: "01900000-0000-7000-8000-000000000009", ExpiresIn: 600, ResendAfter: 60, EmailMasked: "p***@example.com"}, nil).Once()
		rec := doStepUp(t, newStepUpRouter(t, svc, true), "/auth/step-up", `{"action":"billing_cancel"}`)
		require.Equal(t, http.StatusAccepted, rec.Code)
		assert.Contains(t, rec.Body.String(), `"email_masked":"p***@example.com"`)
	})

	t.Run("Happy path: a verified code answers 200 with the step-up token", func(t *testing.T) {
		svc := authmocks.NewMockService(t)
		svc.EXPECT().VerifyStepUp(mock.Anything, campaignTestUserID, "01900000-0000-7000-8000-000000000009", "042917").
			Return(&auth.StepUpToken{StepUpToken: "opaque", ExpiresIn: 600}, nil).Once()
		rec := doStepUp(t, newStepUpRouter(t, svc, true), "/auth/step-up/verify",
			`{"challenge_id":"01900000-0000-7000-8000-000000000009","code":"042917"}`)
		require.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"step_up_token":"opaque"`)
	})
}
