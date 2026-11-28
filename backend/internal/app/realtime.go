package app

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"legnaris/backend/internal/auth"
	"legnaris/backend/internal/campaign"
	"legnaris/backend/internal/realtime"
	"legnaris/backend/shared/apperr"
	"legnaris/backend/shared/logger"
	"legnaris/backend/shared/response"

	"github.com/coder/websocket"
	"github.com/labstack/echo/v5"
)

const (
	realtimeProtocol       = "legnaris.realtime"
	realtimeTicketProtocol = "legnaris.ticket."
	MsgTicketInvalid       = "realtime ticket is invalid or expired"
	MsgConnectionLimit     = "too many realtime connections"
)

type RealtimeController struct {
	tickets *realtime.TicketStore
	manager *realtime.Manager
	origins []string
	logger  logger.StructuredLogger
}

func NewRealtimeController(tickets *realtime.TicketStore, manager *realtime.Manager, origins []string, log logger.StructuredLogger) *RealtimeController {
	return &RealtimeController{
		tickets: tickets,
		manager: manager,
		origins: realtimeOriginPatterns(origins),
		logger:  log,
	}
}

func (rc *RealtimeController) IssueTicket(c *echo.Context) error {
	userID, ok := auth.UserID(c)
	if !ok {
		return apperr.NewError(apperr.CodeUnauthorized, auth.MsgAuthorizationRequired, nil)
	}
	sessionExpiresAt, _ := auth.Expiry(c)
	ticket, err := rc.tickets.IssueFor(userID, sessionExpiresAt)
	if err != nil {
		return apperr.NewError(apperr.CodeInternal, "failed to issue realtime ticket", err)
	}
	return response.OK(c, ticket)
}

func (rc *RealtimeController) Connect(c *echo.Context) error {
	userID, sessionExpiresAt, ok := rc.tickets.Consume(ticketFromRequest(c.Request()))
	if !ok {
		return apperr.NewError(apperr.CodeUnauthorized, MsgTicketInvalid, nil)
	}
	if !rc.manager.ConnectionAllowed(userID) {
		return apperr.NewError(apperr.CodeConnectionLimit, MsgConnectionLimit, nil)
	}

	conn, err := websocket.Accept(c.Response(), c.Request(), &websocket.AcceptOptions{
		Subprotocols:   []string{realtimeProtocol},
		OriginPatterns: rc.origins,
	})
	if err != nil {
		if rc.logger != nil {
			rc.logger.Warn(c.Request().Context(), "realtime websocket handshake failed",
				logger.Attribute{Key: "error", Value: err.Error()})
		}
		return nil
	}
	if response, unwrapErr := echo.UnwrapResponse(c.Response()); unwrapErr == nil {
		response.Committed = true
	}

	if err := rc.manager.Serve(context.Background(), conn, userID, sessionExpiresAt); err != nil && rc.logger != nil {
		rc.logger.Warn(context.Background(), "realtime websocket closed with error",
			logger.Attribute{Key: "error", Value: err.Error()})
	}
	return nil
}

func ticketFromRequest(r *http.Request) string {
	for _, header := range r.Header.Values("Sec-WebSocket-Protocol") {
		for _, protocol := range strings.Split(header, ",") {
			protocol = strings.TrimSpace(protocol)
			if strings.HasPrefix(protocol, realtimeTicketProtocol) {
				return strings.TrimPrefix(protocol, realtimeTicketProtocol)
			}
		}
	}
	return ""
}

func realtimeOriginPatterns(origins []string) []string {
	patterns := make([]string, 0, len(origins))
	for _, origin := range origins {
		parsed, err := url.Parse(origin)
		if err != nil || parsed.Host == "" {
			continue
		}
		patterns = append(patterns, parsed.Host)
	}
	return patterns
}

type campaignMembership struct {
	repository campaign.Repository
}

func (m campaignMembership) Lookup(ctx context.Context, campaignID, userID string) (realtime.Member, bool, error) {
	stored, err := m.repository.FetchByID(ctx, campaignID)
	if errors.Is(err, campaign.ErrNotFound) {
		return realtime.Member{}, false, nil
	}
	if err != nil {
		return realtime.Member{}, false, err
	}
	if !stored.Active() {
		return realtime.Member{}, false, nil
	}
	member, ok := stored.MemberOf(userID)
	if !ok {
		return realtime.Member{}, false, nil
	}
	return realtime.Member{
		UserID:   member.UserID,
		Role:     string(member.Role),
		JoinedAt: member.JoinedAt,
	}, true, nil
}
