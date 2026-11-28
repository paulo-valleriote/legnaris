package app_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"legnaris/backend/internal/app"
	"legnaris/backend/internal/auth"
	"legnaris/backend/internal/chat"
	"legnaris/backend/shared/response"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeChatHistory struct {
	page  chat.MessagePage
	err   error
	query chat.HistoryQuery
}

func (h *fakeChatHistory) History(_ context.Context, query chat.HistoryQuery) (chat.MessagePage, error) {
	h.query = query
	return h.page, h.err
}

func newChatRouter(history app.ChatHistory) *echo.Echo {
	e := echo.New()
	e.HTTPErrorHandler = app.HTTPErrorHandler
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			c.Set(auth.UserIDContextKey, "user-1")
			return next(c)
		}
	})
	e.GET("/campaigns/:id/chat/messages", app.NewChatController(history).History)
	return e
}

func TestChatController_History(t *testing.T) {
	t.Run("Happy path: the before and limit are forwarded and the page is wrapped", func(t *testing.T) {
		history := &fakeChatHistory{page: chat.MessagePage{
			Messages: []chat.MessageView{{ID: "m1", CampaignID: "campaign-1", Text: "hello"}},
			HasMore:  true,
		}}
		e := newChatRouter(history)

		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/campaigns/campaign-1/chat/messages?before=m2&limit=10", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, request)

		require.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "campaign-1", history.query.CampaignID)
		assert.Equal(t, "user-1", history.query.UserID)
		assert.Equal(t, "m2", history.query.Before)
		assert.Equal(t, 10, history.query.Limit)

		var body struct {
			Data chat.HistoryView `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "campaign-1", body.Data.CampaignID)
		require.Len(t, body.Data.Messages, 1)
		assert.Equal(t, "hello", body.Data.Messages[0].Text)
		assert.True(t, body.Data.HasMore)
	})

	t.Run("Edge: an absent limit is forwarded as zero", func(t *testing.T) {
		history := &fakeChatHistory{}
		e := newChatRouter(history)

		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/campaigns/campaign-1/chat/messages", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, request)

		require.Equal(t, http.StatusOK, rec.Code)
		assert.Zero(t, history.query.Limit)
	})

	t.Run("Error: a non-member campaign is not found", func(t *testing.T) {
		e := newChatRouter(&fakeChatHistory{err: chat.ErrCampaignNotFound})

		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/campaigns/campaign-1/chat/messages", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, request)

		assert.Equal(t, http.StatusNotFound, rec.Code)
		var body response.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "CAMPAIGN_NOT_FOUND", body.Error.Code)
	})

	t.Run("Error: an unknown cursor is not found", func(t *testing.T) {
		e := newChatRouter(&fakeChatHistory{err: chat.ErrMessageNotFound})

		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/campaigns/campaign-1/chat/messages?before=missing", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, request)

		assert.Equal(t, http.StatusNotFound, rec.Code)
		var body response.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "NOT_FOUND", body.Error.Code)
	})

	t.Run("Error: an invalid limit is a validation error", func(t *testing.T) {
		e := newChatRouter(&fakeChatHistory{err: chat.ErrInvalidLimit})

		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/campaigns/campaign-1/chat/messages?limit=51", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, request)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		var body response.ErrorResponse
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		assert.Equal(t, "VALIDATION", body.Error.Code)
	})

	t.Run("Error: an explicit zero limit is a validation error", func(t *testing.T) {
		e := newChatRouter(&fakeChatHistory{})

		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/campaigns/campaign-1/chat/messages?limit=0", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, request)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("Error: a non-numeric limit is a validation error", func(t *testing.T) {
		e := newChatRouter(&fakeChatHistory{})

		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/campaigns/campaign-1/chat/messages?limit=nope", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, request)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}
