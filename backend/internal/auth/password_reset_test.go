package auth_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"legnaris/backend/internal/auth"
	"legnaris/backend/internal/user"
	"legnaris/backend/shared/apperr"
)

const resetCode = "042917"

func resetClock(now time.Time) auth.Clock {
	return func() time.Time { return now }
}

func resetChallenge(t *testing.T, now time.Time) *auth.Challenge {
	t.Helper()
	digest, err := auth.NewCodeDigest(strings.Repeat("k", 32))
	require.NoError(t, err)
	return &auth.Challenge{
		ID:           validUserID,
		UserID:       validUserID,
		Purpose:      auth.PurposePasswordReset,
		CodeHash:     digest.Digest(validUserID, auth.PurposePasswordReset, resetCode),
		ExpiresAt:    now.Add(10 * time.Minute),
		CeilingAt:    now.Add(30 * time.Minute),
		CreatedAt:    now,
		LastSentAt:   now,
		LastIntentID: validFamily,
	}
}

func expectResetSpend(m *authMocks) {
	m.hasher.EXPECT().DummyHash().Return(testDummyHash).Once()
	m.hasher.EXPECT().Compare(testDummyHash, "").Return(auth.ErrPasswordMismatch).Once()
}

func TestService_RequestPasswordReset(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	verified := func() *user.User {
		return &user.User{ID: validUserID, Email: testEmail, EmailVerifiedAt: &now}
	}

	t.Run("Happy path: a verified account receives a password_reset code", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, resetClock(now))
		expectResetSpend(m)
		m.users.EXPECT().FetchByEmail(mock.Anything, testEmail).Return(verified(), nil).Once()
		m.expectChallengeIssuance(validUserID, auth.PurposePasswordReset, testEmail)

		require.NoError(t, service.RequestPasswordReset(context.Background(), auth.RequestPasswordResetCommand{Email: "Player@Example.com"}))
	})

	t.Run("Edge: an unknown email answers 202 and spends password work", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, resetClock(now))
		expectResetSpend(m)
		m.users.EXPECT().FetchByEmail(mock.Anything, testEmail).Return(nil, user.ErrUserNotFound).Once()

		require.NoError(t, service.RequestPasswordReset(context.Background(), auth.RequestPasswordResetCommand{Email: testEmail}))
		m.challenges.AssertNotCalled(t, "Insert", mock.Anything, mock.Anything)
	})

	t.Run("Edge: an unverified account gets no email", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, resetClock(now))
		expectResetSpend(m)
		m.users.EXPECT().FetchByEmail(mock.Anything, testEmail).Return(&user.User{ID: validUserID, Email: testEmail}, nil).Once()

		require.NoError(t, service.RequestPasswordReset(context.Background(), auth.RequestPasswordResetCommand{Email: testEmail}))
		m.challenges.AssertNotCalled(t, "Insert", mock.Anything, mock.Anything)
	})

	t.Run("Edge: a deleting account gets no email", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, resetClock(now))
		deleting := verified()
		deleting.Status = user.StatusDeleting
		expectResetSpend(m)
		m.users.EXPECT().FetchByEmail(mock.Anything, testEmail).Return(deleting, nil).Once()

		require.NoError(t, service.RequestPasswordReset(context.Background(), auth.RequestPasswordResetCommand{Email: testEmail}))
		m.challenges.AssertNotCalled(t, "Insert", mock.Anything, mock.Anything)
	})

	t.Run("Error: a malformed email is a bad request", func(t *testing.T) {
		service, _ := newAuthServiceWithClock(t, resetClock(now))
		err := service.RequestPasswordReset(context.Background(), auth.RequestPasswordResetCommand{Email: "not-an-email"})
		assertAppErr(t, err, apperr.CodeInvalidRequest)
	})

	t.Run("Edge: a daily send cap is swallowed so the answer stays uniform", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, resetClock(now))
		expectResetSpend(m)
		m.users.EXPECT().FetchByEmail(mock.Anything, testEmail).Return(verified(), nil).Once()
		m.challenges.EXPECT().CountForUserSince(mock.Anything, validUserID, mock.Anything).Return(0, nil).Once()
		m.mailer.EXPECT().SentSince(mock.Anything, mock.Anything).Return(testChallengePolicy.DailySendCap, nil).Once()

		require.NoError(t, service.RequestPasswordReset(context.Background(), auth.RequestPasswordResetCommand{Email: testEmail}))
		m.mailer.AssertNotCalled(t, "Record", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	})
}

func TestService_ResetPassword(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	const newPassword = testPassword + "-new"
	const newHash = "new-bcrypt-hash"
	verified := func() *user.User {
		return &user.User{ID: validUserID, Email: testEmail, EmailVerifiedAt: &now, PasswordHash: testHash}
	}
	digest, err := auth.NewCodeDigest(strings.Repeat("k", 32))
	require.NoError(t, err)

	expectCommit := func(t *testing.T, m *authMocks, challenge *auth.Challenge) {
		t.Helper()
		m.users.EXPECT().FetchByEmail(mock.Anything, testEmail).Return(verified(), nil).Once()
		m.challenges.EXPECT().FetchActive(mock.Anything, validUserID, auth.PurposePasswordReset).Return(challenge, nil).Once()
		m.challenges.EXPECT().ClaimAttempt(mock.Anything, challenge.ID, now, testChallengePolicy.MaxAttempts).Return(challenge, nil).Once()
		m.challenges.EXPECT().CountForUserSince(mock.Anything, validUserID, mock.Anything).Return(0, nil).Once()
		m.challenges.EXPECT().Consume(mock.Anything, challenge.ID, digest.Digest(validUserID, auth.PurposePasswordReset, resetCode), now).Return(true, nil).Once()
		m.hasher.EXPECT().Hash(newPassword).Return(newHash, nil).Once()
		m.users.EXPECT().UpdatePasswordHash(mock.Anything, validUserID, newHash, now).Return(nil).Once()
		m.refreshTokens.EXPECT().RevokeAllForUser(mock.Anything, validUserID).Return(nil).Once()
		m.tokens.EXPECT().Issue(validUserID).Return(auth.AccessToken{Value: "access-token", ExpiresIn: 900}, nil).Once()
		m.generator.EXPECT().Generate().Return("raw-refresh", nil).Once()
		m.refreshTokens.EXPECT().Create(mock.Anything, mock.Anything).Return(nil).Once()
	}

	t.Run("Happy path: a valid code resets the password, revokes sessions and signs in", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, resetClock(now))
		challenge := resetChallenge(t, now)
		expectCommit(t, m, challenge)

		session, err := service.ResetPassword(context.Background(), auth.ResetPasswordCommand{
			Email: testEmail, Code: resetCode, NewPassword: newPassword,
		})
		require.NoError(t, err)
		require.NotNil(t, session)
		assert.Equal(t, "access-token", session.AccessToken)
	})

	t.Run("Error: a wrong code is an OTP_INVALID without consuming", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, resetClock(now))
		challenge := resetChallenge(t, now)
		m.users.EXPECT().FetchByEmail(mock.Anything, testEmail).Return(verified(), nil).Once()
		m.challenges.EXPECT().FetchActive(mock.Anything, validUserID, auth.PurposePasswordReset).Return(challenge, nil).Once()
		m.challenges.EXPECT().ClaimAttempt(mock.Anything, challenge.ID, now, testChallengePolicy.MaxAttempts).Return(challenge, nil).Once()
		m.challenges.EXPECT().CountForUserSince(mock.Anything, validUserID, mock.Anything).Return(0, nil).Once()

		_, err := service.ResetPassword(context.Background(), auth.ResetPasswordCommand{
			Email: testEmail, Code: "999999", NewPassword: newPassword,
		})
		assertAppErr(t, err, apperr.CodeOTPInvalid)
		m.challenges.AssertNotCalled(t, "Consume", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("Error: an expired code is an OTP_INVALID", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, resetClock(now))
		challenge := resetChallenge(t, now)
		challenge.ExpiresAt = now.Add(-time.Minute)
		m.users.EXPECT().FetchByEmail(mock.Anything, testEmail).Return(verified(), nil).Once()
		m.challenges.EXPECT().FetchActive(mock.Anything, validUserID, auth.PurposePasswordReset).Return(challenge, nil).Once()
		m.challenges.EXPECT().ClaimAttempt(mock.Anything, challenge.ID, now, testChallengePolicy.MaxAttempts).Return(nil, auth.ErrChallengeUnusable).Once()
		m.challenges.EXPECT().Fetch(mock.Anything, challenge.ID).Return(challenge, nil).Once()

		_, err := service.ResetPassword(context.Background(), auth.ResetPasswordCommand{
			Email: testEmail, Code: resetCode, NewPassword: newPassword,
		})
		assertAppErr(t, err, apperr.CodeOTPInvalid)
	})

	t.Run("Error: a used code (no active challenge) is an OTP_INVALID", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, resetClock(now))
		m.users.EXPECT().FetchByEmail(mock.Anything, testEmail).Return(verified(), nil).Once()
		m.challenges.EXPECT().FetchActive(mock.Anything, validUserID, auth.PurposePasswordReset).Return(nil, auth.ErrChallengeNotFound).Once()

		_, err := service.ResetPassword(context.Background(), auth.ResetPasswordCommand{
			Email: testEmail, Code: resetCode, NewPassword: newPassword,
		})
		assertAppErr(t, err, apperr.CodeOTPInvalid)
	})

	t.Run("Error: an unknown email is an OTP_INVALID", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, resetClock(now))
		m.users.EXPECT().FetchByEmail(mock.Anything, testEmail).Return(nil, user.ErrUserNotFound).Once()
		m.hasher.EXPECT().DummyHash().Return(testDummyHash).Once()
		m.hasher.EXPECT().Compare(testDummyHash, newPassword).Return(auth.ErrPasswordMismatch).Once()

		_, err := service.ResetPassword(context.Background(), auth.ResetPasswordCommand{
			Email: testEmail, Code: resetCode, NewPassword: newPassword,
		})
		assertAppErr(t, err, apperr.CodeOTPInvalid)
	})

	t.Run("Error: a deleting account is refused like the login", func(t *testing.T) {
		deleting := verified()
		deleting.Status = user.StatusDeleting
		service, m := newAuthServiceWithClock(t, resetClock(now))
		m.users.EXPECT().FetchByEmail(mock.Anything, testEmail).Return(deleting, nil).Once()
		m.observer.EXPECT().LoginFailure().Once()

		_, err := service.ResetPassword(context.Background(), auth.ResetPasswordCommand{
			Email: testEmail, Code: resetCode, NewPassword: newPassword,
		})
		assertAppErr(t, err, apperr.CodeUnauthorized)
	})

	t.Run("Error: an unverified account is an OTP_INVALID", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, resetClock(now))
		m.users.EXPECT().FetchByEmail(mock.Anything, testEmail).Return(&user.User{ID: validUserID, Email: testEmail}, nil).Once()

		_, err := service.ResetPassword(context.Background(), auth.ResetPasswordCommand{
			Email: testEmail, Code: resetCode, NewPassword: newPassword,
		})
		assertAppErr(t, err, apperr.CodeOTPInvalid)
	})

	t.Run("Error: a short password is a bad request", func(t *testing.T) {
		service, _ := newAuthServiceWithClock(t, resetClock(now))
		_, err := service.ResetPassword(context.Background(), auth.ResetPasswordCommand{
			Email: testEmail, Code: resetCode, NewPassword: "short",
		})
		assertAppErr(t, err, apperr.CodeInvalidRequest)
	})

	t.Run("Error: a long password is a typed 422 with max_bytes", func(t *testing.T) {
		service, _ := newAuthServiceWithClock(t, resetClock(now))
		_, err := service.ResetPassword(context.Background(), auth.ResetPasswordCommand{
			Email: testEmail, Code: resetCode, NewPassword: strings.Repeat("a", 73),
		})
		assertAppErr(t, err, apperr.CodePasswordTooLong)

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, auth.MsgPasswordTooLong, appErr.Message)
		assert.Equal(t, map[string]any{"max_bytes": 72}, appErr.Details)
	})

	t.Run("Error: a multibyte password over 72 bytes is a typed 422 with max_bytes", func(t *testing.T) {
		service, _ := newAuthServiceWithClock(t, resetClock(now))
		_, err := service.ResetPassword(context.Background(), auth.ResetPasswordCommand{
			Email: testEmail, Code: resetCode, NewPassword: strings.Repeat("😀", 19),
		})
		assertAppErr(t, err, apperr.CodePasswordTooLong)

		var appErr *apperr.Error
		require.ErrorAs(t, err, &appErr)
		assert.Equal(t, map[string]any{"max_bytes": 72}, appErr.Details)
	})

	t.Run("Error: a missing code is a bad request", func(t *testing.T) {
		service, _ := newAuthServiceWithClock(t, resetClock(now))
		_, err := service.ResetPassword(context.Background(), auth.ResetPasswordCommand{
			Email: testEmail, NewPassword: newPassword,
		})
		assertAppErr(t, err, apperr.CodeInvalidRequest)
	})

	t.Run("Error: a password update failure is internal", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, resetClock(now))
		challenge := resetChallenge(t, now)
		m.users.EXPECT().FetchByEmail(mock.Anything, testEmail).Return(verified(), nil).Once()
		m.challenges.EXPECT().FetchActive(mock.Anything, validUserID, auth.PurposePasswordReset).Return(challenge, nil).Once()
		m.challenges.EXPECT().ClaimAttempt(mock.Anything, challenge.ID, now, testChallengePolicy.MaxAttempts).Return(challenge, nil).Once()
		m.challenges.EXPECT().CountForUserSince(mock.Anything, validUserID, mock.Anything).Return(0, nil).Once()
		m.challenges.EXPECT().Consume(mock.Anything, challenge.ID, mock.Anything, now).Return(true, nil).Once()
		m.hasher.EXPECT().Hash(newPassword).Return(newHash, nil).Once()
		m.users.EXPECT().UpdatePasswordHash(mock.Anything, validUserID, newHash, now).Return(errors.New("write down")).Once()

		_, err := service.ResetPassword(context.Background(), auth.ResetPasswordCommand{
			Email: testEmail, Code: resetCode, NewPassword: newPassword,
		})
		assertAppErr(t, err, apperr.CodeInternal)
	})

	t.Run("Error: a refresh revocation failure is internal", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, resetClock(now))
		challenge := resetChallenge(t, now)
		m.users.EXPECT().FetchByEmail(mock.Anything, testEmail).Return(verified(), nil).Once()
		m.challenges.EXPECT().FetchActive(mock.Anything, validUserID, auth.PurposePasswordReset).Return(challenge, nil).Once()
		m.challenges.EXPECT().ClaimAttempt(mock.Anything, challenge.ID, now, testChallengePolicy.MaxAttempts).Return(challenge, nil).Once()
		m.challenges.EXPECT().CountForUserSince(mock.Anything, validUserID, mock.Anything).Return(0, nil).Once()
		m.challenges.EXPECT().Consume(mock.Anything, challenge.ID, mock.Anything, now).Return(true, nil).Once()
		m.hasher.EXPECT().Hash(newPassword).Return(newHash, nil).Once()
		m.users.EXPECT().UpdatePasswordHash(mock.Anything, validUserID, newHash, now).Return(nil).Once()
		m.refreshTokens.EXPECT().RevokeAllForUser(mock.Anything, validUserID).Return(errors.New("revoke down")).Once()

		_, err := service.ResetPassword(context.Background(), auth.ResetPasswordCommand{
			Email: testEmail, Code: resetCode, NewPassword: newPassword,
		})
		assertAppErr(t, err, apperr.CodeInternal)
	})
}
