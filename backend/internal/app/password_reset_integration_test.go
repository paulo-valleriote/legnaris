package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"legnaris/backend/internal/auth"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/response"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestIntegration_PasswordReset(t *testing.T) {
	h, mdb, _ := newIntegrationStack(t, nil)
	ctx := context.Background()

	const email = "password-reset@example.com"
	const newPassword = authPassword + "-new"
	oldCookies := registerAuthUser(t, h, mdb, email, "reset-user")

	forgot := doRequest(t, h, http.MethodPost, "/auth/password/forgot",
		fmt.Sprintf(`{"email":%q}`, email))
	require.Equal(t, http.StatusAccepted, forgot.Code, forgot.Body.String())
	assert.JSONEq(t, `{"data":{"delivery":"email"}}`, forgot.Body.String())

	cooldown := doRequest(t, h, http.MethodPost, "/auth/password/forgot",
		fmt.Sprintf(`{"email":%q}`, email))
	require.Equal(t, http.StatusTooManyRequests, cooldown.Code, cooldown.Body.String())
	assert.NotEmpty(t, cooldown.Header().Get("Retry-After"))

	var intent struct {
		Template string `bson:"template"`
		Payload  struct {
			Code    string `bson:"code"`
			Purpose string `bson:"purpose"`
		} `bson:"payload"`
	}
	require.NoError(t, mdb.Collection("email_outbox").
		FindOne(ctx, bson.M{"status": "pending"}).Decode(&intent))
	require.Equal(t, "password_reset", intent.Template)
	require.Equal(t, "password_reset", intent.Payload.Purpose)
	require.Regexp(t, codePattern, intent.Payload.Code)

	overlong := fmt.Sprintf(`{"email":%q,"code":%q,"new_password":%q}`, email, intent.Payload.Code, strings.Repeat("a", 73))
	rejected := doRequest(t, h, http.MethodPost, "/auth/password/reset", overlong)
	require.Equal(t, http.StatusUnprocessableEntity, rejected.Code, rejected.Body.String())

	var rejectedBody response.ErrorResponse
	require.NoError(t, json.Unmarshal(rejected.Body.Bytes(), &rejectedBody))
	assert.Equal(t, string(apperr.CodePasswordTooLong), rejectedBody.Error.Code)
	assert.Equal(t, auth.MsgPasswordTooLong, rejectedBody.Error.Message)
	assert.Equal(t, map[string]any{"max_bytes": float64(72)}, rejectedBody.Error.Details)

	resetBody := fmt.Sprintf(`{"email":%q,"code":%q,"new_password":%q}`, email, intent.Payload.Code, newPassword)
	reset := doRequest(t, h, http.MethodPost, "/auth/password/reset", resetBody)
	require.Equal(t, http.StatusOK, reset.Code, reset.Body.String())
	assert.NotEmpty(t, cookiesFrom(t, reset).refresh, "the reset signs the account in")

	reused := doRequest(t, h, http.MethodPost, "/auth/password/reset", resetBody)
	require.Equal(t, http.StatusUnauthorized, reused.Code, reused.Body.String())
	assert.Equal(t, "OTP_INVALID", campaignErrorCode(t, reused))

	revoked := authPost(t, h, "/auth/refresh", oldCookies, oldCookies.csrf)
	require.Equal(t, http.StatusUnauthorized, revoked.Code, "the reset revokes the old refresh token")

	oldLogin := doRequest(t, h, http.MethodPost, "/auth/login",
		fmt.Sprintf(`{"email":%q,"password":%q}`, email, authPassword))
	require.Equal(t, http.StatusUnauthorized, oldLogin.Code, "the old password no longer signs in")

	newLogin := doRequest(t, h, http.MethodPost, "/auth/login",
		fmt.Sprintf(`{"email":%q,"password":%q}`, email, newPassword))
	require.Equal(t, http.StatusOK, newLogin.Code, newLogin.Body.String())
	assert.NotEmpty(t, cookiesFrom(t, newLogin).refresh)

	unknown := doRequest(t, h, http.MethodPost, "/auth/password/forgot", `{"email":"missing-reset@example.com"}`)
	require.Equal(t, http.StatusAccepted, unknown.Code)
	assert.JSONEq(t, `{"data":{"delivery":"email"}}`, unknown.Body.String())
	count, err := mdb.Collection("email_outbox").CountDocuments(ctx, bson.M{"to": "missing-reset@example.com"})
	require.NoError(t, err)
	assert.EqualValues(t, 0, count, "an unknown address receives nothing")
}
