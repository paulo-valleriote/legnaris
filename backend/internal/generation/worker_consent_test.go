package generation_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"legnaris/backend/internal/generation"
	"legnaris/backend/internal/llm"
	"legnaris/backend/internal/llmconsent"
	"legnaris/backend/shared/apperr"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestWorkerProcess_Consent(t *testing.T) {
	revoked := apperr.NewError(apperr.CodeLLMConsentRequired, llmconsent.MsgConsentRequired, nil)
	tests := []struct {
		name       string
		gateErr    error
		firstCall  *string
		callErr    error
		docDeleted bool
	}{
		{name: "Edge: revoked after the claim, the provider is never called and nothing is refunded twice", gateErr: revoked, docDeleted: true},
		{name: "Edge: revoked while the job was being created, the job fails and is refunded", gateErr: revoked},
		{name: "Error: a consent read failure fails closed and refunds", gateErr: errors.New("mongo down")},
		{name: "Edge: revoked before a transport retry, the retry is not sent", gateErr: revoked, firstCall: new(string), callErr: llm.ErrTransient},
		{name: "Edge: revoked before a schema repair, the repair is not sent", gateErr: revoked, firstCall: &[]string{invalidOutput}[0]},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fixedNow := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
			f := newUnrecordedWorkerFixtureWithNow(t, 5, func() time.Time { return fixedNow })
			f.jobs.EXPECT().RecordPrompt(mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
			f.expectTemplate(t)
			f.expectClaim(dailyReservation)
			if tc.firstCall != nil {
				f.consent.EXPECT().Gate(mock.Anything, userID).Return(nil).Once()
				f.generateReturns(*tc.firstCall, tc.callErr)
			}
			f.consent.EXPECT().Gate(mock.Anything, userID).Return(tc.gateErr).Once()
			f.expectTerminalTx(generation.ErrorCodeProviderFailed, !tc.docDeleted, dailyReservation)
			if !tc.docDeleted {
				f.expectDailyRefund()
			}

			require.NoError(t, f.worker.Process(context.Background(), jobID))
		})
	}
}
