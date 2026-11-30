package chat

import (
	"context"
	"errors"
	"strings"
	"time"

	"legnaris/backend/internal/realtime"
)

type HandlerService interface {
	Send(ctx context.Context, command SendCommand) (MessageView, error)
	Resume(ctx context.Context, query ResumeQuery) (MessagePage, error)
	Delete(ctx context.Context, command DeleteCommand) (MessageView, error)
}

type Broadcaster interface {
	Broadcast(campaignID string, event any)
	BroadcastSince(campaignID string, event any, since time.Time)
}

type Handler struct {
	service     HandlerService
	broadcaster Broadcaster
}

func NewHandler(service HandlerService, broadcaster Broadcaster) *Handler {
	return &Handler{service: service, broadcaster: broadcaster}
}

func (h *Handler) Handle(ctx context.Context, client realtime.Connection, envelope realtime.ClientEnvelope) error {
	campaignID := strings.TrimSpace(envelope.CampaignID)
	if campaignID == "" {
		return realtime.NewClientError(realtime.CodeInvalidMessage, "campaign_id is required")
	}
	switch envelope.Type {
	case realtime.ClientSend:
		if _, ok := client.Member(campaignID); !ok {
			return realtime.NewClientError(realtime.CodeNotSubscribed, "subscribe to the campaign before sending")
		}
		message, err := h.service.Send(ctx, SendCommand{
			CampaignID: campaignID,
			UserID:     client.UserID(),
			ClientID:   envelope.ClientID,
			Text:       envelope.Text,
		})
		if err != nil {
			return chatError(err)
		}
		h.broadcaster.Broadcast(campaignID, MessageEvent{
			Type:       realtime.EventMessage,
			CampaignID: campaignID,
			ClientID:   envelope.ClientID,
			Message:    message,
		})
		return nil
	case realtime.ClientResume:
		if _, ok := client.Member(campaignID); !ok {
			return realtime.NewClientError(realtime.CodeNotSubscribed, "subscribe to the campaign before resuming")
		}
		page, err := h.service.Resume(ctx, ResumeQuery{
			CampaignID:   campaignID,
			UserID:       client.UserID(),
			After:        envelope.After,
			DeletedAfter: envelope.DeletedAfter,
			Limit:        envelope.Limit,
		})
		if err != nil {
			return chatError(err)
		}
		return client.Send(MessagesEvent{
			Type:           realtime.EventMessages,
			CampaignID:     campaignID,
			Messages:       page.Messages,
			HasMore:        page.HasMore,
			DeletedHasMore: page.DeletedHasMore,
			DeletedCursor:  page.DeletedCursor,
			AfterCursor:    page.AfterCursor,
			SyncedAt:       page.SyncedAt,
		})
	case realtime.ClientDelete:
		if _, ok := client.Member(campaignID); !ok {
			return realtime.NewClientError(realtime.CodeNotSubscribed, "subscribe to the campaign before deleting")
		}
		message, err := h.service.Delete(ctx, DeleteCommand{
			CampaignID: campaignID,
			UserID:     client.UserID(),
			MessageID:  envelope.MessageID,
		})
		if err != nil {
			return chatError(err)
		}
		h.broadcaster.BroadcastSince(campaignID, DeletedEvent{
			Type:       realtime.EventDeleted,
			CampaignID: campaignID,
			Message:    message,
		}, message.CreatedAt)
		return nil
	default:
		return realtime.NewClientError(realtime.CodeInvalidMessage, "unknown chat message type")
	}
}

func chatError(err error) error {
	var rateErr *RateLimitedError
	if errors.As(err, &rateErr) {
		return &realtime.ClientError{
			Code:       realtime.CodeRateLimited,
			Message:    "too many messages; wait before sending again",
			RetryAfter: rateErr.RetryAfter,
		}
	}
	switch {
	case errors.Is(err, ErrCampaignNotFound):
		return realtime.NewClientError(realtime.CodeCampaignNotFound, "campaign not found")
	case errors.Is(err, ErrMessageEmpty):
		return realtime.NewClientError(realtime.CodeMessageEmpty, "message is empty")
	case errors.Is(err, ErrMessageTooLong):
		return realtime.NewClientError(realtime.CodeMessageTooLong, "message is too long")
	case errors.Is(err, ErrMessageNotFound):
		return realtime.NewClientError(realtime.CodeMessageNotFound, "message not found")
	case errors.Is(err, ErrForbidden):
		return realtime.NewClientError(realtime.CodeForbidden, "only the author or a GM can delete this message")
	case errors.Is(err, ErrInvalidLimit), errors.Is(err, ErrInvalidCursor):
		return realtime.NewClientError(realtime.CodeInvalidMessage, "invalid pagination cursor or limit")
	case errors.Is(err, ErrInvalidDeletedAfter):
		return realtime.NewClientError(realtime.CodeInvalidMessage, "invalid deleted_after")
	default:
		return realtime.NewClientError(realtime.CodeInternal, "chat request failed")
	}
}
