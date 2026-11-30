package auth_test

import (
	"context"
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

func stepUpClock(now time.Time) auth.Clock {
	return func() time.Time { return now }
}

func stepUpChallenge(t *testing.T, now time.Time, action string) *auth.Challenge {
	t.Helper()
	digest, err := auth.NewCodeDigest(strings.Repeat("k", 32))
	require.NoError(t, err)
	return &auth.Challenge{
		ID:         validUserID,
		UserID:     validUserID,
		Purpose:    auth.PurposeStepUp,
		Action:     action,
		CodeHash:   digest.Digest(validUserID, auth.PurposeStepUp, "042917"),
		ExpiresAt:  now.Add(10 * time.Minute),
		CeilingAt:  now.Add(30 * time.Minute),
		CreatedAt:  now,
		LastSentAt: now,
	}
}

func TestService_IssueStepUp(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	active := &user.User{ID: validUserID, Email: testEmail, EmailVerifiedAt: &now}

	t.Run("Happy path: an active account gets a masked step-up challenge", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, stepUpClock(now))
		m.users.EXPECT().FetchByID(mock.Anything, validUserID).Return(active, nil).Once()
		m.expectChallengeIssuance(validUserID, auth.PurposeStepUp, testEmail)

		issued, err := service.IssueStepUp(context.Background(), validUserID, auth.StepUpActionCancel)
		require.NoError(t, err)
		require.NotNil(t, issued)
		assert.NotEmpty(t, issued.ChallengeID)
		assert.Equal(t, 600, issued.ExpiresIn)
		assert.Equal(t, 60, issued.ResendAfter)
		assert.Equal(t, "p***@example.com", issued.EmailMasked)
	})

	t.Run("Error: an unknown action is a validation error", func(t *testing.T) {
		service, _ := newAuthServiceWithClock(t, stepUpClock(now))
		_, err := service.IssueStepUp(context.Background(), validUserID, "transfer_money")
		assertAppErr(t, err, apperr.CodeValidation)
	})

	t.Run("Error: a deleting account is forbidden", func(t *testing.T) {
		deleting := *active
		deleting.Status = user.StatusDeleting
		service, m := newAuthServiceWithClock(t, stepUpClock(now))
		m.users.EXPECT().FetchByID(mock.Anything, validUserID).Return(&deleting, nil).Once()

		_, err := service.IssueStepUp(context.Background(), validUserID, auth.StepUpActionRefund)
		assertAppErr(t, err, apperr.CodeForbidden)
	})
}

func TestService_VerifyStepUp(t *testing.T) {
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

	t.Run("Happy path: a valid code issues a grant bound to the action", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, stepUpClock(now))
		challenge := stepUpChallenge(t, now, auth.StepUpActionCancel)
		m.challenges.EXPECT().ClaimAttempt(mock.Anything, challenge.ID, now, testChallengePolicy.MaxAttempts).Return(challenge, nil).Once()
		m.challenges.EXPECT().CountForUserSince(mock.Anything, validUserID, mock.Anything).Return(0, nil).Once()
		m.challenges.EXPECT().Consume(mock.Anything, challenge.ID, mock.Anything, now).Return(true, nil).Once()
		m.stepUp.EXPECT().Create(mock.Anything, mock.MatchedBy(func(grant *auth.StepUpGrant) bool {
			return grant.UserID == validUserID && grant.Action == auth.StepUpActionCancel && grant.TokenHash != ""
		})).Return(nil).Once()

		token, err := service.VerifyStepUp(context.Background(), validUserID, challenge.ID, "042917")
		require.NoError(t, err)
		require.NotNil(t, token)
		assert.NotEmpty(t, token.StepUpToken)
		assert.Equal(t, 600, token.ExpiresIn)
	})

	t.Run("Error: another user's challenge is a uniform OTP_INVALID", func(t *testing.T) {
		service, m := newAuthServiceWithClock(t, stepUpClock(now))
		challenge := stepUpChallenge(t, now, auth.StepUpActionCancel)
		m.challenges.EXPECT().ClaimAttempt(mock.Anything, challenge.ID, now, testChallengePolicy.MaxAttempts).Return(challenge, nil).Once()
		m.challenges.EXPECT().CountForUserSince(mock.Anything, validUserID, mock.Anything).Return(0, nil).Once()

		_, err := service.VerifyStepUp(context.Background(), "01900000-0000-7000-8000-0000000000aa", challenge.ID, "042917")
		assertAppErr(t, err, apperr.CodeOTPInvalid)
	})
}

func TestService_ConsumeStepUp(t *testing.T) {
	tests := []struct {
		name      string
		token     string
		storeErr  error
		wantCode  apperr.Code
		wantStore bool
	}{
		{name: "Error: a missing token requires step-up", wantCode: apperr.CodeStepUpRequired},
		{name: "Error: a forged token is invalid", token: "forged", storeErr: auth.ErrStepUpGrantNotFound, wantCode: apperr.CodeStepUpInvalid, wantStore: true},
		{name: "Error: an expired or consumed token requires step-up", token: "used", storeErr: auth.ErrStepUpGrantUnusable, wantCode: apperr.CodeStepUpRequired, wantStore: true},
		{name: "Happy path: a live grant is consumed", token: "live", wantStore: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			service, m := newAuthService(t)
			if tc.wantStore {
				m.stepUp.EXPECT().Consume(mock.Anything, mock.Anything, validUserID, auth.StepUpActionRefund, mock.Anything).
					Return(&auth.StepUpGrant{}, tc.storeErr).Once()
			}
			err := service.ConsumeStepUp(context.Background(), validUserID, auth.StepUpActionRefund, tc.token)
			if tc.wantCode != "" {
				assertAppErr(t, err, tc.wantCode)
				return
			}
			require.NoError(t, err)
		})
	}

	t.Run("Error: an unknown action is a validation error", func(t *testing.T) {
		service, _ := newAuthService(t)
		err := service.ConsumeStepUp(context.Background(), validUserID, "nope", "token")
		assertAppErr(t, err, apperr.CodeValidation)
	})
}

func TestValidStepUpAction_AdminWrite(t *testing.T) {
	t.Run("Happy path: the admin write action is valid", func(t *testing.T) {
		assert.True(t, auth.ValidStepUpAction(auth.StepUpActionAdminWrite))
	})

	t.Run("Error: an unknown action stays invalid", func(t *testing.T) {
		assert.False(t, auth.ValidStepUpAction("admin_delete"))
	})
}
