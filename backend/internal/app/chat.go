package app

import (
	"context"
	"errors"
	"strconv"

	"legnaris/backend/internal/auth"
	"legnaris/backend/internal/campaign"
	"legnaris/backend/internal/chat"
	"legnaris/backend/internal/user"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/response"

	"github.com/labstack/echo/v5"
)

type ChatHistory interface {
	History(ctx context.Context, query chat.HistoryQuery) (chat.MessagePage, error)
}

type ChatController struct {
	history ChatHistory
}

func NewChatController(history ChatHistory) *ChatController {
	return &ChatController{history: history}
}

func (cc *ChatController) History(c *echo.Context) error {
	userID, _ := auth.UserID(c)
	limit := 0
	if raw := c.QueryParam("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return apperr.NewError(apperr.CodeValidation, "limit must be an integer", err)
		}
		if parsed < 1 {
			return apperr.NewError(apperr.CodeValidation, "limit must be at least 1", nil)
		}
		limit = parsed
	}
	page, err := cc.history.History(c.Request().Context(), chat.HistoryQuery{
		CampaignID: c.Param("id"),
		UserID:     userID,
		Before:     c.QueryParam("before"),
		Limit:      limit,
	})
	if err != nil {
		return chatHistoryError(err)
	}
	return response.OK(c, chat.HistoryView{
		CampaignID: c.Param("id"),
		Messages:   page.Messages,
		HasMore:    page.HasMore,
	})
}

func chatHistoryError(err error) error {
	switch {
	case errors.Is(err, chat.ErrCampaignNotFound):
		return apperr.NewError(apperr.CodeCampaignNotFound, "campaign not found", err)
	case errors.Is(err, chat.ErrMessageNotFound):
		return apperr.NewError(apperr.CodeNotFound, "message not found", err)
	case errors.Is(err, chat.ErrInvalidLimit), errors.Is(err, chat.ErrInvalidCursor):
		return apperr.NewError(apperr.CodeValidation, "invalid pagination cursor or limit", err)
	default:
		return apperr.NewError(apperr.CodeInternal, "failed to read chat history", err)
	}
}

type chatMembership struct {
	repository campaign.Repository
}

func (m chatMembership) Lookup(ctx context.Context, campaignID, userID string) (chat.Member, bool, error) {
	stored, err := m.repository.FetchByID(ctx, campaignID)
	if errors.Is(err, campaign.ErrNotFound) {
		return chat.Member{}, false, nil
	}
	if err != nil {
		return chat.Member{}, false, err
	}
	if !stored.Active() {
		return chat.Member{}, false, nil
	}
	member, ok := stored.MemberOf(userID)
	if !ok {
		return chat.Member{}, false, nil
	}
	return chat.Member{
		UserID:   member.UserID,
		Role:     string(member.Role),
		JoinedAt: member.JoinedAt,
	}, true, nil
}

type chatUserLookup struct {
	users user.Repository
}

func (l chatUserLookup) Username(ctx context.Context, userID string) (string, error) {
	stored, err := l.users.FetchByID(ctx, userID)
	if errors.Is(err, user.ErrUserNotFound) {
		return "", chat.ErrAuthorNotFound
	}
	if err != nil {
		return "", err
	}
	if stored.IsDeleting() {
		return "", chat.ErrAuthorNotFound
	}
	return stored.Username, nil
}
