package generation_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"legnaris/backend/internal/generation"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"legnaris/backend/shared/apperr"
)

const discardID = "0190a1b2-0000-7000-8000-0000000000d1"

var fixedNowTime = time.Date(2026, 11, 14, 10, 0, 0, 0, time.UTC)

func succeededDoc(id string) generation.Document {
	return generation.Document{
		ID: id, UserID: userID, TemplateID: templateID, Kind: "character", Concept: validText,
		Status: generation.StatusSucceeded, Values: map[string]any{"name": "Brom"},
		CreatedAt: fixedNowTime.Add(-time.Minute), ExpiresAt: fixedNowTime.Add(time.Hour),
	}
}

func TestService_Discard(t *testing.T) {
	tests := []struct {
		name      string
		id        string
		find      []any
		discard   *bool
		discardEr error
		wantCode  apperr.Code
		wantHTTP  int
		wantCalls bool
	}{
		{name: "Happy path: a succeeded draft is discarded", id: discardID, find: []any{succeededDoc(discardID), nil}, discard: boolPtr(true)},
		{name: "Edge: an invalid id is refused before the store", id: "not-a-uuid", wantCode: apperr.CodeInvalidRequest, wantHTTP: 400},
		{name: "Error: a missing or foreign generation is 404", id: discardID, find: []any{generation.Document{}, generation.ErrNotFound}, wantCode: apperr.CodeNotFound, wantHTTP: 404},
		{name: "Error: a queued generation is 409 and nothing changes", id: discardID, find: []any{queuedWithStatus(generation.StatusQueued), nil}, wantCode: apperr.CodeConflict, wantHTTP: 409},
		{name: "Error: a running generation is 409", id: discardID, find: []any{queuedWithStatus(generation.StatusRunning), nil}, wantCode: apperr.CodeConflict, wantHTTP: 409},
		{name: "Error: a failed generation is 409", id: discardID, find: []any{queuedWithStatus(generation.StatusFailed), nil}, wantCode: apperr.CodeConflict, wantHTTP: 409},
		{name: "Error: an accepted generation is 409", id: discardID, find: []any{queuedWithStatus(generation.StatusAccepted), nil}, wantCode: apperr.CodeConflict, wantHTTP: 409},
		{name: "Error: a race that accept wins is 409", id: discardID, find: []any{succeededDoc(discardID), nil, queuedWithStatus(generation.StatusAccepted), nil}, discard: boolPtr(false), wantCode: apperr.CodeConflict, wantHTTP: 409},
		{name: "Error: a race that a repeat discard wins is 404", id: discardID, find: []any{succeededDoc(discardID), nil, generation.Document{}, generation.ErrNotFound}, discard: boolPtr(false), wantCode: apperr.CodeNotFound, wantHTTP: 404},
		{name: "Error: a store failure during discard is 500", id: discardID, find: []any{succeededDoc(discardID), nil}, discardEr: errors.New("store down"), wantCode: apperr.CodeInternal, wantHTTP: 500},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, defaultCfg())
			for i := 0; i < len(tc.find); i += 2 {
				doc, err := tc.find[i].(generation.Document), tc.find[i+1]
				f.store.EXPECT().FindOwned(mock.Anything, userID, tc.id).Return(doc, asErr(err)).Once()
			}
			if tc.discard != nil {
				f.store.EXPECT().Discard(mock.Anything, userID, tc.id, fixedNowTime).Return(*tc.discard, tc.discardEr).Once()
			} else if tc.discardEr != nil {
				f.store.EXPECT().Discard(mock.Anything, userID, tc.id, fixedNowTime).Return(false, tc.discardEr).Once()
			}

			err := f.svc.Discard(context.Background(), userID, tc.id)
			if tc.wantCode == "" {
				require.NoError(t, err)
				return
			}
			requireCode(t, err, tc.wantCode, tc.wantHTTP)
		})
	}
}

func TestService_PendingGenerationID(t *testing.T) {
	tests := []struct {
		name    string
		newest  *generation.Document
		err     error
		wantID  string
		wantOK  bool
		wantErr bool
	}{
		{name: "Happy path: a succeeded, unexpired, undiscarded newest draft is pending", newest: docPtr(succeededDoc(discardID)), wantID: discardID, wantOK: true},
		{name: "Edge: no generation means nothing is pending", wantOK: false},
		{name: "Edge: an accepted newest generation is not pending", newest: docPtr(queuedWithStatus(generation.StatusAccepted)), wantOK: false},
		{name: "Edge: a failed newest generation is not pending", newest: docPtr(queuedWithStatus(generation.StatusFailed)), wantOK: false},
		{name: "Edge: a running newest generation is not pending", newest: docPtr(queuedWithStatus(generation.StatusRunning)), wantOK: false},
		{name: "Edge: a discarded newest draft is not pending", newest: docPtrWith(succeededDoc(discardID), func(d *generation.Document) { d.DiscardedAt = &fixedNowTime }), wantOK: false},
		{name: "Edge: a draft at its expiry instant is not pending", newest: docPtrWith(succeededDoc(discardID), func(d *generation.Document) { d.ExpiresAt = fixedNowTime }), wantOK: false},
		{name: "Error: a store failure is a 500", err: errors.New("store down"), wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f := newFixture(t, defaultCfg())
			if tc.err != nil {
				f.store.EXPECT().NewestNotFailed(mock.Anything, userID).Return(generation.Document{}, false, tc.err).Once()
			} else if tc.newest == nil {
				f.store.EXPECT().NewestNotFailed(mock.Anything, userID).Return(generation.Document{}, false, nil).Once()
			} else {
				f.store.EXPECT().NewestNotFailed(mock.Anything, userID).Return(*tc.newest, true, nil).Once()
			}

			id, ok, err := f.svc.PendingGenerationID(context.Background(), userID)
			if tc.wantErr {
				requireCode(t, err, apperr.CodeInternal, 500)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantOK, ok)
			assert.Equal(t, tc.wantID, id)
		})
	}
}

func TestService_FetchExposesJobDetails(t *testing.T) {
	level := 3
	finished := fixedNowTime
	accepted := succeededDoc(discardID)
	accepted.Status = generation.StatusAccepted
	accepted.SheetID = "0190a1b2-0000-7000-8000-0000000000e1"
	accepted.FinishedAt = &finished
	accepted.PartyLevel = &level
	accepted.Threat = "strong"

	f := newFixture(t, defaultCfg())
	f.store.EXPECT().FindOwned(mock.Anything, userID, discardID).Return(accepted, nil).Once()

	view, err := f.svc.Fetch(context.Background(), userID, discardID)
	require.NoError(t, err)
	assert.Equal(t, validText, view.Concept)
	assert.Equal(t, accepted.SheetID, view.SheetID)
	require.NotNil(t, view.FinishedAt)
	assert.Equal(t, finished, *view.FinishedAt)
	require.NotNil(t, view.PartyLevel)
	assert.Equal(t, 3, *view.PartyLevel)
	assert.Equal(t, "strong", view.Threat)
}

func TestService_FetchHidesSheetIDUntilAccepted(t *testing.T) {
	doc := succeededDoc(discardID)
	doc.SheetID = "0190a1b2-0000-7000-8000-0000000000e1"
	f := newFixture(t, defaultCfg())
	f.store.EXPECT().FindOwned(mock.Anything, userID, discardID).Return(doc, nil).Once()
	f.templates.EXPECT().FetchTemplate(mock.Anything, mock.Anything).Return(nil, errors.New("skip name")).Maybe()

	view, err := f.svc.Fetch(context.Background(), userID, discardID)
	require.NoError(t, err)
	assert.Empty(t, view.SheetID)
	assert.Nil(t, view.FinishedAt)
	assert.Nil(t, view.PartyLevel)
}

func queuedWithStatus(status generation.Status) generation.Document {
	doc := succeededDoc(discardID)
	doc.Status = status
	doc.Values = nil
	return doc
}

func docPtr(d generation.Document) *generation.Document {
	return &d
}

func docPtrWith(d generation.Document, mutate func(*generation.Document)) *generation.Document {
	mutate(&d)
	return &d
}

func boolPtr(b bool) *bool {
	return &b
}

func asErr(err any) error {
	if err == nil {
		return nil
	}
	return err.(error)
}
