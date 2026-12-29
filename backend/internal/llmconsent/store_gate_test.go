package llmconsent_test

import (
	"context"
	"testing"

	"legnaris/backend/internal/llmconsent"
	"legnaris/backend/internal/llmconsent/mocks"
	"legnaris/backend/shared/apperr"

	"github.com/stretchr/testify/require"
)

func TestStoreGate(t *testing.T) {
	tests := []struct {
		name     string
		record   llmconsent.Record
		storeErr error
		wantCode apperr.Code
		wantIs   error
	}{
		{name: "Edge: a cleared consent is refused", wantCode: apperr.CodeLLMConsentRequired},
		{name: "Error: a missing user is not found", storeErr: llmconsent.ErrUserNotFound, wantCode: apperr.CodeNotFound},
		{name: "Error: a store failure is returned", storeErr: errStore, wantIs: errStore},
		{name: "Happy path: the current consent passes", record: consentedAt(llmconsent.Version)},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := mocks.NewMockConsentStore(t)
			store.EXPECT().Fetch(context.Background(), "user-1").Return(tc.record, tc.storeErr).Once()

			err := llmconsent.NewStoreGate(store).Gate(context.Background(), "user-1")

			switch {
			case tc.wantCode != "":
				_ = requireAppCode(t, err, tc.wantCode)
			case tc.wantIs != nil:
				require.ErrorIs(t, err, tc.wantIs)
			default:
				require.NoError(t, err)
			}
		})
	}
}
