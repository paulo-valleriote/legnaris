package chat

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"legnaris/backend/internal/platform/ratelimit"
	"legnaris/backend/shared/idgen"
)

type Option func(*Service)

func WithNow(now func() time.Time) Option {
	return func(s *Service) {
		if now != nil {
			s.now = now
		}
	}
}

func WithRateLimiter(limiter ratelimit.Allower) Option {
	return func(s *Service) {
		s.limiter = limiter
	}
}

func WithIDGenerator(newID func() (string, error)) Option {
	return func(s *Service) {
		if newID != nil {
			s.newID = newID
		}
	}
}

type Service struct {
	store      Store
	membership Membership
	users      UserLookup
	limiter    ratelimit.Allower
	now        func() time.Time
	newID      func() (string, error)
}

func NewService(store Store, membership Membership, users UserLookup, opts ...Option) *Service {
	s := &Service{
		store:      store,
		membership: membership,
		users:      users,
		now:        time.Now,
		newID:      idgen.New,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *Service) Send(ctx context.Context, command SendCommand) (MessageView, error) {
	if strings.TrimSpace(command.Text) == "" {
		return MessageView{}, ErrMessageEmpty
	}
	if utf8.RuneCountInString(command.Text) > MaxTextRunes {
		return MessageView{}, ErrMessageTooLong
	}
	member, ok, err := s.member(ctx, command.CampaignID, command.UserID)
	if err != nil {
		return MessageView{}, err
	}
	if !ok {
		return MessageView{}, ErrCampaignNotFound
	}
	if s.limiter != nil {
		allowed, retryAfter := s.limiter.Allow(command.CampaignID+":"+command.UserID, s.limiter.Now())
		if !allowed {
			return MessageView{}, &RateLimitedError{RetryAfter: retryAfter}
		}
	}
	username, err := s.users.Username(ctx, command.UserID)
	if err != nil {
		return MessageView{}, fmt.Errorf("chat: author lookup: %w", err)
	}
	if strings.TrimSpace(username) == "" {
		return MessageView{}, ErrAuthorUnavailable
	}
	id, err := s.newID()
	if err != nil {
		return MessageView{}, fmt.Errorf("chat: generate message id: %w", err)
	}
	message := Message{
		ID:             id,
		CampaignID:     command.CampaignID,
		AuthorID:       member.UserID,
		AuthorUsername: username,
		AuthorRole:     member.Role,
		Text:           command.Text,
		CreatedAt:      s.now().UTC(),
	}
	if err := s.store.Insert(ctx, message); err != nil {
		return MessageView{}, err
	}
	return toView(message), nil
}

type RateLimitedError struct {
	RetryAfter time.Duration
}

func (e *RateLimitedError) Error() string {
	return "chat: too many messages"
}

func (s *Service) Delete(ctx context.Context, command DeleteCommand) (MessageView, error) {
	member, ok, err := s.member(ctx, command.CampaignID, command.UserID)
	if err != nil {
		return MessageView{}, err
	}
	if !ok {
		return MessageView{}, ErrCampaignNotFound
	}
	message, err := s.store.Fetch(ctx, command.CampaignID, command.MessageID)
	if err != nil {
		return MessageView{}, err
	}
	if message.CreatedAt.Before(member.JoinedAt) {
		return MessageView{}, ErrMessageNotFound
	}
	if message.AuthorID != command.UserID && member.Role != RoleGM {
		return MessageView{}, ErrForbidden
	}
	if message.Deleted {
		return toView(message), nil
	}
	deleted, err := s.store.Delete(ctx, command.CampaignID, command.MessageID, s.now().UTC(), command.UserID)
	if err != nil {
		return MessageView{}, err
	}
	return toView(deleted), nil
}

func (s *Service) History(ctx context.Context, query HistoryQuery) (MessagePage, error) {
	member, ok, err := s.member(ctx, query.CampaignID, query.UserID)
	if err != nil {
		return MessagePage{}, err
	}
	if !ok {
		return MessagePage{}, ErrCampaignNotFound
	}
	limit, err := historyLimit(query.Limit)
	if err != nil {
		return MessagePage{}, err
	}
	var before *Cursor
	if query.Before != "" {
		cursorMessage, err := s.store.Fetch(ctx, query.CampaignID, query.Before)
		if err != nil {
			return MessagePage{}, err
		}
		if cursorMessage.CreatedAt.Before(member.JoinedAt) {
			return MessagePage{}, ErrMessageNotFound
		}
		before = &Cursor{CreatedAt: cursorMessage.CreatedAt, ID: cursorMessage.ID}
	}
	messages, hasMore, err := s.store.History(ctx, query.CampaignID, member.JoinedAt, before, limit)
	if err != nil {
		return MessagePage{}, err
	}
	return messagePage(messages, hasMore), nil
}

func (s *Service) Resume(ctx context.Context, query ResumeQuery) (MessagePage, error) {
	member, ok, err := s.member(ctx, query.CampaignID, query.UserID)
	if err != nil {
		return MessagePage{}, err
	}
	if !ok {
		return MessagePage{}, ErrCampaignNotFound
	}
	if query.After == "" {
		return MessagePage{}, ErrInvalidCursor
	}
	limit, err := resumeLimit(query.Limit)
	if err != nil {
		return MessagePage{}, err
	}
	cursorMessage, err := s.store.Fetch(ctx, query.CampaignID, query.After)
	if err != nil {
		return MessagePage{}, err
	}
	if cursorMessage.CreatedAt.Before(member.JoinedAt) {
		return MessagePage{}, ErrMessageNotFound
	}
	messages, hasMore, err := s.store.After(ctx, query.CampaignID, member.JoinedAt, Cursor{
		CreatedAt: cursorMessage.CreatedAt,
		ID:        cursorMessage.ID,
	}, limit)
	if err != nil {
		return MessagePage{}, err
	}
	return messagePage(messages, hasMore), nil
}

func (s *Service) member(ctx context.Context, campaignID, userID string) (Member, bool, error) {
	if strings.TrimSpace(campaignID) == "" || userID == "" {
		return Member{}, false, nil
	}
	member, ok, err := s.membership.Lookup(ctx, campaignID, userID)
	if err != nil {
		return Member{}, false, fmt.Errorf("chat: membership lookup: %w", err)
	}
	return member, ok, nil
}

func historyLimit(limit int) (int, error) {
	if limit == 0 {
		return HistoryLimit, nil
	}
	if limit < 1 || limit > HistoryLimit {
		return 0, ErrInvalidLimit
	}
	return limit, nil
}

func resumeLimit(limit int) (int, error) {
	if limit == 0 {
		return ResumeLimit, nil
	}
	if limit < 1 || limit > ResumeLimit {
		return 0, ErrInvalidLimit
	}
	return limit, nil
}

func messagePage(messages []Message, hasMore bool) MessagePage {
	views := make([]MessageView, len(messages))
	for i, message := range messages {
		views[i] = toView(message)
	}
	return MessagePage{Messages: views, HasMore: hasMore}
}

func toView(message Message) MessageView {
	text := message.Text
	if message.Deleted {
		text = ""
	}
	return MessageView{
		ID:         message.ID,
		CampaignID: message.CampaignID,
		Author: AuthorView{
			UserID:   message.AuthorID,
			Username: message.AuthorUsername,
			Role:     message.AuthorRole,
		},
		Text:      text,
		CreatedAt: message.CreatedAt,
		Deleted:   message.Deleted,
	}
}
