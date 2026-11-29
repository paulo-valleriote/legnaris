package app_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"legnaris/backend/internal/app"
	"legnaris/backend/internal/auth"
	authmocks "legnaris/backend/internal/auth/mocks"
	"legnaris/backend/shared/apperr"
)

const passwordResetEmail = "player@example.com"

func newPasswordResetRouter(t *testing.T, svc auth.Service) http.Handler {
	t.Helper()
	e := echo.New()
	e.HTTPErrorHandler = app.HTTPErrorHandler
	controller := app.NewAuthController(svc)
	e.POST("/auth/password/forgot", controller.ForgotPassword)
	e.POST("/auth/password/reset", controller.ResetPassword)
	return e
}

func doPasswordResetRequest(t *testing.T, h http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestPasswordResetRoutes_Forgot(t *testing.T) {
	t.Run("Happy path: a known or unknown email answers 202 with the email delivery", func(t *testing.T) {
		svc := authmocks.NewMockService(t)
		svc.EXPECT().RequestPasswordReset(mock.Anything, auth.RequestPasswordResetCommand{Email: passwordResetEmail}).
			Return(nil).Once()

		rec := doPasswordResetRequest(t, newPasswordResetRouter(t, svc), "/auth/password/forgot", `{"email":"`+passwordResetEmail+`"}`)
		require.Equal(t, http.StatusAccepted, rec.Code)
		assert.JSONEq(t, `{"data":{"delivery":"email"}}`, rec.Body.String())
		assert.Empty(t, rec.Result().Cookies())
	})

	t.Run("Error: a blank email is rejected before the service", func(t *testing.T) {
		svc := authmocks.NewMockService(t)
		rec := doPasswordResetRequest(t, newPasswordResetRouter(t, svc), "/auth/password/forgot", `{"email":"   "}`)
		require.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Equal(t, string(apperr.CodeInvalidRequest), campaignErrorCode(t, rec))
	})

	t.Run("Error: a rate limit from the service keeps the 429 and Retry-After", func(t *testing.T) {
		svc := authmocks.NewMockService(t)
		svc.EXPECT().RequestPasswordReset(mock.Anything, mock.Anything).
			Return(apperr.NewError(apperr.CodeRateLimited, "too many", nil).WithRetryAfter(time.Minute)).Once()
		rec := doPasswordResetRequest(t, newPasswordResetRouter(t, svc), "/auth/password/forgot", `{"email":"`+passwordResetEmail+`"}`)
		require.Equal(t, http.StatusTooManyRequests, rec.Code)
		assert.Equal(t, "60", rec.Header().Get("Retry-After"))
	})

	t.Run("Error: a malformed body is 400 INVALID_JSON", func(t *testing.T) {
		svc := authmocks.NewMockService(t)
		rec := doPasswordResetRequest(t, newPasswordResetRouter(t, svc), "/auth/password/forgot", `{"email":`)
		require.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Equal(t, string(apperr.CodeInvalidJSON), campaignErrorCode(t, rec))
	})
}

func TestPasswordResetRoutes_Reset(t *testing.T) {
	t.Run("Happy path: a valid reset answers 200 with the session body and cookies", func(t *testing.T) {
		svc := authmocks.NewMockService(t)
		svc.EXPECT().ResetPassword(mock.Anything, auth.ResetPasswordCommand{
			Email: passwordResetEmail, Code: "042917", NewPassword: authPassword,
		}).Return(session(), nil).Once()

		rec := doPasswordResetRequest(t, newPasswordResetRouter(t, svc), "/auth/password/reset",
			`{"email":"`+passwordResetEmail+`","code":"042917","new_password":"`+authPassword+`"}`)
		require.Equal(t, http.StatusOK, rec.Code)
		assertSessionCookies(t, rec)
		assertSessionBody(t, rec)
	})

	t.Run("Error: an invalid code is 401 OTP_INVALID", func(t *testing.T) {
		svc := authmocks.NewMockService(t)
		svc.EXPECT().ResetPassword(mock.Anything, mock.Anything).
			Return(nil, apperr.NewError(apperr.CodeOTPInvalid, auth.MsgOTPInvalid, nil)).Once()

		rec := doPasswordResetRequest(t, newPasswordResetRouter(t, svc), "/auth/password/reset",
			`{"email":"`+passwordResetEmail+`","code":"999999","new_password":"`+authPassword+`"}`)
		require.Equal(t, http.StatusUnauthorized, rec.Code)
		assert.Equal(t, string(apperr.CodeOTPInvalid), campaignErrorCode(t, rec))
	})

	t.Run("Error: a short password is 400 INVALID_REQUEST", func(t *testing.T) {
		svc := authmocks.NewMockService(t)
		svc.EXPECT().ResetPassword(mock.Anything, mock.Anything).
			Return(nil, apperr.NewError(apperr.CodeInvalidRequest, auth.MsgPasswordTooShort, nil)).Once()

		rec := doPasswordResetRequest(t, newPasswordResetRouter(t, svc), "/auth/password/reset",
			`{"email":"`+passwordResetEmail+`","code":"042917","new_password":"short"}`)
		require.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Equal(t, string(apperr.CodeInvalidRequest), campaignErrorCode(t, rec))
	})

	t.Run("Error: a malformed body is 400 INVALID_JSON", func(t *testing.T) {
		svc := authmocks.NewMockService(t)
		rec := doPasswordResetRequest(t, newPasswordResetRouter(t, svc), "/auth/password/reset", `{"email":`)
		require.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Equal(t, string(apperr.CodeInvalidJSON), campaignErrorCode(t, rec))
	})
}
