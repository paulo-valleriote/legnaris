package chat_test

import (
	"context"
	"testing"
	"time"

	"legnaris/backend/internal/chat"
	"legnaris/backend/internal/realtime"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeConnection struct {
	userID  string
	members map[string]realtime.Member
	sent    []any
}

func (c *fakeConnection) UserID() string {
	return c.userID
}

func (c *fakeConnection) Member(campaignID string) (realtime.Member, bool) {
	member, ok := c.members[campaignID]
	return member, ok
}

func (c *fakeConnection) Send(event any) error {
	c.sent = append(c.sent, event)
	return nil
}

type fakeHandlerService struct {
	sendView    chat.MessageView
	sendErr     error
	sendCmd     chat.SendCommand
	resumePage  chat.MessagePage
	resumeErr   error
	resumeQuery chat.ResumeQuery
	deleteView  chat.MessageView
	deleteErr   error
	deleteCmd   chat.DeleteCommand
}

func (s *fakeHandlerService) Send(_ context.Context, command chat.SendCommand) (chat.MessageView, error) {
	s.sendCmd = command
	return s.sendView, s.sendErr
}

func (s *fakeHandlerService) Resume(_ context.Context, query chat.ResumeQuery) (chat.MessagePage, error) {
	s.resumeQuery = query
	return s.resumePage, s.resumeErr
}

func (s *fakeHandlerService) Delete(_ context.Context, command chat.DeleteCommand) (chat.MessageView, error) {
	s.deleteCmd = command
	return s.deleteView, s.deleteErr
}

type fakeBroadcaster struct {
	campaignID string
	event      any
	since      time.Time
	sinceCalls int
}

func (b *fakeBroadcaster) Broadcast(campaignID string, event any) {
	b.campaignID = campaignID
	b.event = event
}

func (b *fakeBroadcaster) BroadcastSince(campaignID string, event any, since time.Time) {
	b.campaignID = campaignID
	b.event = event
	b.since = since
	b.sinceCalls++
}

func newHandlerConnection(campaignID string) *fakeConnection {
	return &fakeConnection{
		userID: "user-1",
		members: map[string]realtime.Member{
			campaignID: {UserID: "user-1", Role: "player", JoinedAt: time.Unix(100, 0)},
		},
	}
}

func TestHandler_Send(t *testing.T) {
	t.Run("Happy path: a subscribed member sends and the event is broadcast", func(t *testing.T) {
		service := &fakeHandlerService{sendView: chat.MessageView{ID: "m1", CampaignID: "campaign-1", Text: "hello"}}
		broadcaster := &fakeBroadcaster{}
		handler := chat.NewHandler(service, broadcaster)
		conn := newHandlerConnection("campaign-1")

		err := handler.Handle(context.Background(), conn, realtime.ClientEnvelope{
			Type:       realtime.ClientSend,
			CampaignID: "campaign-1",
			ClientID:   "client-1",
			Text:       "hello",
		})

		require.NoError(t, err)
		assert.Equal(t, "campaign-1", service.sendCmd.CampaignID)
		assert.Equal(t, "user-1", service.sendCmd.UserID)
		assert.Equal(t, "client-1", service.sendCmd.ClientID)
		assert.Equal(t, "hello", service.sendCmd.Text)
		assert.Equal(t, "campaign-1", broadcaster.campaignID)
		event, ok := broadcaster.event.(chat.MessageEvent)
		require.True(t, ok)
		assert.Equal(t, realtime.EventMessage, event.Type)
		assert.Equal(t, "client-1", event.ClientID)
		assert.Equal(t, "m1", event.Message.ID)
		assert.Empty(t, conn.sent)
	})

	t.Run("Error: a connection that did not subscribe cannot send", func(t *testing.T) {
		service := &fakeHandlerService{}
		handler := chat.NewHandler(service, &fakeBroadcaster{})
		conn := &fakeConnection{userID: "user-1", members: map[string]realtime.Member{}}

		err := handler.Handle(context.Background(), conn, realtime.ClientEnvelope{
			Type:       realtime.ClientSend,
			CampaignID: "campaign-1",
			Text:       "hello",
		})

		var clientErr *realtime.ClientError
		require.ErrorAs(t, err, &clientErr)
		assert.Equal(t, realtime.CodeNotSubscribed, clientErr.Code)
		assert.Empty(t, service.sendCmd.CampaignID)
	})

	t.Run("Error: a rate-limited send carries the retry delay", func(t *testing.T) {
		service := &fakeHandlerService{sendErr: &chat.RateLimitedError{RetryAfter: 7 * time.Second}}
		handler := chat.NewHandler(service, &fakeBroadcaster{})
		conn := newHandlerConnection("campaign-1")

		err := handler.Handle(context.Background(), conn, realtime.ClientEnvelope{
			Type:       realtime.ClientSend,
			CampaignID: "campaign-1",
			Text:       "hello",
		})

		var clientErr *realtime.ClientError
		require.ErrorAs(t, err, &clientErr)
		assert.Equal(t, realtime.CodeRateLimited, clientErr.Code)
		assert.Equal(t, 7*time.Second, clientErr.RetryAfter)
	})

	t.Run("Error: a chat error maps to the protocol code", func(t *testing.T) {
		service := &fakeHandlerService{sendErr: chat.ErrMessageTooLong}
		handler := chat.NewHandler(service, &fakeBroadcaster{})
		conn := newHandlerConnection("campaign-1")

		err := handler.Handle(context.Background(), conn, realtime.ClientEnvelope{
			Type:       realtime.ClientSend,
			CampaignID: "campaign-1",
			Text:       "hello",
		})

		var clientErr *realtime.ClientError
		require.ErrorAs(t, err, &clientErr)
		assert.Equal(t, realtime.CodeMessageTooLong, clientErr.Code)
	})
}

func TestHandler_Resume(t *testing.T) {
	t.Run("Happy path: the missing page is sent to the reconnecting connection", func(t *testing.T) {
		syncedAt := time.Unix(200, 0).UTC()
		deletedCursor := time.Unix(150, 0).UTC()
		service := &fakeHandlerService{resumePage: chat.MessagePage{
			Messages:       []chat.MessageView{{ID: "m2", CampaignID: "campaign-1", Text: "next"}},
			HasMore:        true,
			DeletedHasMore: true,
			DeletedCursor:  &deletedCursor,
			AfterCursor:    "m2",
			SyncedAt:       syncedAt,
		}}
		handler := chat.NewHandler(service, &fakeBroadcaster{})
		conn := newHandlerConnection("campaign-1")

		err := handler.Handle(context.Background(), conn, realtime.ClientEnvelope{
			Type:         realtime.ClientResume,
			CampaignID:   "campaign-1",
			After:        "m1",
			DeletedAfter: "2026-11-30T11:00:00Z",
		})

		require.NoError(t, err)
		assert.Equal(t, "m1", service.resumeQuery.After)
		assert.Equal(t, "2026-11-30T11:00:00Z", service.resumeQuery.DeletedAfter)
		require.Len(t, conn.sent, 1)
		event, ok := conn.sent[0].(chat.MessagesEvent)
		require.True(t, ok)
		assert.Equal(t, realtime.EventMessages, event.Type)
		require.Len(t, event.Messages, 1)
		assert.Equal(t, "m2", event.Messages[0].ID)
		assert.True(t, event.HasMore)
		assert.True(t, event.DeletedHasMore)
		require.NotNil(t, event.DeletedCursor)
		assert.True(t, event.DeletedCursor.Equal(deletedCursor))
		assert.Equal(t, "m2", event.AfterCursor)
		assert.True(t, event.SyncedAt.Equal(syncedAt))
	})

	t.Run("Error: a malformed deleted_after maps to an invalid message", func(t *testing.T) {
		service := &fakeHandlerService{resumeErr: chat.ErrInvalidDeletedAfter}
		handler := chat.NewHandler(service, &fakeBroadcaster{})
		conn := newHandlerConnection("campaign-1")

		err := handler.Handle(context.Background(), conn, realtime.ClientEnvelope{
			Type:         realtime.ClientResume,
			CampaignID:   "campaign-1",
			After:        "m1",
			DeletedAfter: "yesterday",
		})

		var clientErr *realtime.ClientError
		require.ErrorAs(t, err, &clientErr)
		assert.Equal(t, realtime.CodeInvalidMessage, clientErr.Code)
		assert.Equal(t, "invalid deleted_after", clientErr.Message)
	})

	t.Run("Error: resume without an after id maps to an invalid message", func(t *testing.T) {
		service := &fakeHandlerService{resumeErr: chat.ErrInvalidCursor}
		handler := chat.NewHandler(service, &fakeBroadcaster{})
		conn := newHandlerConnection("campaign-1")

		err := handler.Handle(context.Background(), conn, realtime.ClientEnvelope{
			Type:       realtime.ClientResume,
			CampaignID: "campaign-1",
		})

		var clientErr *realtime.ClientError
		require.ErrorAs(t, err, &clientErr)
		assert.Equal(t, realtime.CodeInvalidMessage, clientErr.Code)
	})
}

func TestHandler_Delete(t *testing.T) {
	t.Run("Happy path: a delete is broadcast as a tombstone", func(t *testing.T) {
		createdAt := time.Unix(100, 0)
		service := &fakeHandlerService{deleteView: chat.MessageView{ID: "m1", CampaignID: "campaign-1", CreatedAt: createdAt, Deleted: true}}
		broadcaster := &fakeBroadcaster{}
		handler := chat.NewHandler(service, broadcaster)
		conn := newHandlerConnection("campaign-1")

		err := handler.Handle(context.Background(), conn, realtime.ClientEnvelope{
			Type:       realtime.ClientDelete,
			CampaignID: "campaign-1",
			MessageID:  "m1",
		})

		require.NoError(t, err)
		assert.Equal(t, "m1", service.deleteCmd.MessageID)
		event, ok := broadcaster.event.(chat.DeletedEvent)
		require.True(t, ok)
		assert.Equal(t, realtime.EventDeleted, event.Type)
		assert.True(t, event.Message.Deleted)
		assert.Equal(t, createdAt, broadcaster.since)
		assert.Equal(t, 1, broadcaster.sinceCalls)
		assert.Empty(t, conn.sent)
	})

	t.Run("Error: a forbidden delete maps to the protocol code", func(t *testing.T) {
		service := &fakeHandlerService{deleteErr: chat.ErrForbidden}
		handler := chat.NewHandler(service, &fakeBroadcaster{})
		conn := newHandlerConnection("campaign-1")

		err := handler.Handle(context.Background(), conn, realtime.ClientEnvelope{
			Type:       realtime.ClientDelete,
			CampaignID: "campaign-1",
			MessageID:  "m1",
		})

		var clientErr *realtime.ClientError
		require.ErrorAs(t, err, &clientErr)
		assert.Equal(t, realtime.CodeForbidden, clientErr.Code)
	})

	t.Run("Error: an unsubscribed connection cannot delete", func(t *testing.T) {
		handler := chat.NewHandler(&fakeHandlerService{}, &fakeBroadcaster{})
		conn := &fakeConnection{userID: "user-1", members: map[string]realtime.Member{}}

		err := handler.Handle(context.Background(), conn, realtime.ClientEnvelope{
			Type:       realtime.ClientDelete,
			CampaignID: "campaign-1",
			MessageID:  "m1",
		})

		var clientErr *realtime.ClientError
		require.ErrorAs(t, err, &clientErr)
		assert.Equal(t, realtime.CodeNotSubscribed, clientErr.Code)
	})
}

func TestHandler_InvalidType(t *testing.T) {
	handler := chat.NewHandler(&fakeHandlerService{}, &fakeBroadcaster{})
	conn := newHandlerConnection("campaign-1")

	err := handler.Handle(context.Background(), conn, realtime.ClientEnvelope{
		Type:       "unknown",
		CampaignID: "campaign-1",
	})

	var clientErr *realtime.ClientError
	require.ErrorAs(t, err, &clientErr)
	assert.Equal(t, realtime.CodeInvalidMessage, clientErr.Code)
}
