package app_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"legnaris/backend/internal/app"
	"legnaris/backend/internal/auth"
	"legnaris/backend/internal/feedback"
	"legnaris/backend/shared/apperr"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

type feedbackSubmitterFunc func(context.Context, string, feedback.Command) error

func (f feedbackSubmitterFunc) Submit(ctx context.Context, userID string, cmd feedback.Command) error {
	return f(ctx, userID, cmd)
}

func TestFeedbackController_Submit(t *testing.T) {
	valid := `{"category":"bug","message":"broken","page":"/sheets","app_version":"1.0.0"}`
	tests := []struct {
		name       string
		withUser   bool
		body       string
		serviceErr error
		wantStatus int
	}{
		{name: "Happy path: stored is 204", withUser: true, body: valid, wantStatus: http.StatusNoContent},
		{name: "Error: unauthenticated is 401", body: valid, wantStatus: http.StatusUnauthorized},
		{name: "Edge: empty body is 400", withUser: true, wantStatus: http.StatusBadRequest},
		{name: "Edge: unknown field is 400", withUser: true, body: `{"user_id":"x"}`, wantStatus: http.StatusBadRequest},
		{name: "Edge: oversized body is refused", withUser: true, body: `{"message":"` + strings.Repeat("a", 20<<10) + `"}`, wantStatus: http.StatusBadRequest},
		{name: "Error: invalid input is 400", withUser: true, body: valid, serviceErr: apperr.NewError(apperr.CodeInvalidRequest, feedback.MsgMessage, nil), wantStatus: http.StatusBadRequest},
		{name: "Error: rate limited is 429", withUser: true, body: valid, serviceErr: apperr.NewError(apperr.CodeRateLimited, feedback.MsgRateLimited, nil), wantStatus: http.StatusTooManyRequests},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := feedbackSubmitterFunc(func(_ context.Context, userID string, cmd feedback.Command) error {
				assert.Equal(t, "user-1", userID)
				assert.Equal(t, feedback.Command{Category: "bug", Message: "broken", Page: "/sheets", AppVersion: "1.0.0", Browser: "test-agent"}, cmd)
				return tt.serviceErr
			})
			e := echo.New()
			e.HTTPErrorHandler = app.HTTPErrorHandler
			e.POST("/feedback", app.NewFeedbackController(service).Submit, func(next echo.HandlerFunc) echo.HandlerFunc {
				return func(c *echo.Context) error {
					if tt.withUser {
						c.Set(auth.UserIDContextKey, "user-1")
					}
					return next(c)
				}
			})
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/feedback", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("User-Agent", "test-agent")
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)
			assert.Equal(t, tt.wantStatus, rec.Code, rec.Body.String())
		})
	}
}
