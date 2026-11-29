package auth_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
	"legnaris/backend/internal/auth"
	"legnaris/backend/internal/auth/mocks"
	"legnaris/backend/internal/events"
	usermocks "legnaris/backend/internal/user/mocks"
	"legnaris/backend/shared/db"
	"legnaris/backend/shared/db/dbtest"
)

func TestIntegration_IssueChallenge_ConcurrentIssuanceKeepsOneActive(t *testing.T) {
	ctx := context.Background()
	client := dbtest.Client(t)
	mdb := dbtest.Adopt(t, client, dbtest.NewDatabaseName(t))
	require.NoError(t, db.EnsureIndexes(ctx, mdb))

	digest, err := auth.NewCodeDigest(strings.Repeat("k", 32))
	require.NoError(t, err)
	mailer := mocks.NewMockCodeMailer(t)
	mailer.EXPECT().SentSince(mock.Anything, mock.Anything).Return(0, nil).Twice()
	mailer.EXPECT().
		Record(mock.Anything, mock.Anything, testEmail, auth.PurposeVerifyEmail, challengeTestCode, 10, challengeTestNow).
		Return(nil).
		Twice()
	codeObs := mocks.NewMockChallengeObserver(t)
	codeObs.EXPECT().ChallengeIssued(auth.PurposeVerifyEmail).Twice()

	service := auth.NewService(
		usermocks.NewMockRepository(t),
		mocks.NewMockRefreshTokenRepository(t),
		mocks.NewMockPasswordHasher(t),
		mocks.NewMockTokenManager(t),
		mocks.NewMockRefreshTokenGenerator(t),
		auth.NewCSRFTokenManager([]byte(testCSRFSecret)),
		mocks.NewMockObserver(t),
		auth.Config{RefreshTTL: testRefreshTTL, Now: func() time.Time { return challengeTestNow }},
		&captureLog{},
		auth.ChallengeDeps{
			Repository: auth.NewChallengeRepository(mdb),
			Generator:  fixedCodeGenerator{code: challengeTestCode},
			Digest:     digest,
			Mailer:     mailer,
			Observer:   codeObs,
			Policy:     challengeTestPolicy,
		},
		events.NoOp{},
	)

	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i := range errs {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			_, errs[index] = service.IssueChallenge(ctx, auth.IssueChallengeCommand{
				UserID:  validUserID,
				Email:   testEmail,
				Purpose: auth.PurposeVerifyEmail,
			})
		}(i)
	}
	wg.Wait()
	for _, err := range errs {
		require.NoError(t, err)
	}

	active, err := mdb.Collection("auth_challenges").CountDocuments(ctx, bson.D{
		{Key: "user_id", Value: validUserID},
		{Key: "purpose", Value: string(auth.PurposeVerifyEmail)},
		{Key: "consumed_at", Value: nil},
	})
	require.NoError(t, err)
	assert.EqualValues(t, 1, active, "concurrent issuance must leave exactly one active challenge")

	total, err := mdb.Collection("auth_challenges").CountDocuments(ctx, bson.D{
		{Key: "user_id", Value: validUserID},
		{Key: "purpose", Value: string(auth.PurposeVerifyEmail)},
	})
	require.NoError(t, err)
	assert.EqualValues(t, 2, total, "the losing issuance closes the winner and inserts its own code")
}
