package chat

import (
	"context"
	"errors"
	"fmt"
	"sort"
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
	if errors.Is(err, ErrAuthorNotFound) {
		return MessageView{}, ErrForbidden
	}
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
		return s.view(ctx, message), nil
	}
	deleted, err := s.store.Delete(ctx, command.CampaignID, command.MessageID, s.now().UTC(), command.UserID)
	if err != nil {
		return MessageView{}, err
	}
	return s.view(ctx, deleted), nil
}

func (s *Service) view(ctx context.Context, message Message) MessageView {
	page, err := s.messagePage(ctx, []Message{message}, false)
	if err == nil && len(page.Messages) == 1 {
		return page.Messages[0]
	}
	return toView(message)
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
	return s.messagePage(ctx, messages, hasMore)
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
	syncedAt := s.now().UTC()
	deletedAfter, err := parseDeletedAfter(query.DeletedAfter, member.JoinedAt, syncedAt)
	if err != nil {
		return MessagePage{}, err
	}
	messages, hasMore, err := s.store.After(ctx, query.CampaignID, member.JoinedAt, Cursor{
		CreatedAt: cursorMessage.CreatedAt,
		ID:        cursorMessage.ID,
	}, limit)
	if err != nil {
		return MessagePage{}, err
	}
	var tombstones []Message
	var deletedHasMore bool
	if deletedAfter != nil {
		tombstones, deletedHasMore, err = s.store.DeletedAfter(ctx, query.CampaignID, member.JoinedAt, *deletedAfter, limit)
		if err != nil {
			return MessagePage{}, err
		}
	}
	merged, afterCursor, deletedCursor, newCut, deletedCut := buildResumePage(messages, tombstones, limit)
	page, err := s.messagePage(ctx, merged, hasMore || newCut)
	if err != nil {
		return MessagePage{}, err
	}
	page.DeletedHasMore = deletedHasMore || deletedCut
	page.DeletedCursor = deletedCursor
	page.AfterCursor = afterCursor
	page.SyncedAt = syncedAt
	return page, nil
}

func parseDeletedAfter(value string, joinedAt, now time.Time) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, ErrInvalidDeletedAfter
	}
	if parsed.After(now) {
		parsed = now
	}
	if parsed.Before(joinedAt) {
		parsed = joinedAt
	}
	return &parsed, nil
}

func buildResumePage(messages, tombstones []Message, limit int) ([]Message, string, *time.Time, bool, bool) {
	sortResumeMessages(messages)
	sortResumeTombstones(tombstones)

	tombstoneSlots := len(tombstones)
	if tombstoneSlots > limit {
		tombstoneSlots = limit
	}
	if len(messages) > 0 && tombstoneSlots > limit/2 {
		tombstoneSlots = limit / 2
		if tombstoneSlots == 0 {
			tombstoneSlots = 1
		}
	}
	newSlots := limit - tombstoneSlots

	newCut := len(messages) > newSlots
	if newCut {
		messages = messages[:newSlots]
	}
	deletedCut := len(tombstones) > tombstoneSlots
	if deletedCut {
		tombstones = tombstones[:tombstoneSlots]
	}

	afterCursor := ""
	if len(messages) > 0 {
		afterCursor = messages[len(messages)-1].ID
	}
	var deletedCursor *time.Time
	for _, tombstone := range tombstones {
		deletedCursor = laterDeletion(deletedCursor, tombstone)
	}

	return mergeResumeMessages(messages, tombstones), afterCursor, deletedCursor, newCut, deletedCut
}

func sortResumeMessages(messages []Message) {
	sort.SliceStable(messages, func(i, j int) bool {
		if messages[i].CreatedAt.Equal(messages[j].CreatedAt) {
			return messages[i].ID < messages[j].ID
		}
		return messages[i].CreatedAt.Before(messages[j].CreatedAt)
	})
}

func sortResumeTombstones(tombstones []Message) {
	sort.SliceStable(tombstones, func(i, j int) bool {
		left, right := tombstones[i].DeletedAt, tombstones[j].DeletedAt
		switch {
		case left == nil && right == nil:
			return tombstones[i].ID < tombstones[j].ID
		case left == nil:
			return false
		case right == nil:
			return true
		case left.Equal(*right):
			return tombstones[i].ID < tombstones[j].ID
		default:
			return left.Before(*right)
		}
	})
}

func mergeResumeMessages(messages, tombstones []Message) []Message {
	merged := make(map[string]Message, len(messages)+len(tombstones))
	order := make([]string, 0, len(messages)+len(tombstones))
	add := func(message Message, overwrite bool) {
		if _, ok := merged[message.ID]; !ok {
			order = append(order, message.ID)
		}
		if _, ok := merged[message.ID]; !ok || overwrite {
			merged[message.ID] = message
		}
	}
	for _, message := range messages {
		add(message, false)
	}
	for _, message := range tombstones {
		add(message, true)
	}

	page := make([]Message, 0, len(order))
	for _, id := range order {
		page = append(page, merged[id])
	}
	sortResumeMessages(page)
	return page
}

func laterDeletion(cursor *time.Time, message Message) *time.Time {
	if !message.Deleted || message.DeletedAt == nil {
		return cursor
	}
	if cursor != nil && !message.DeletedAt.After(*cursor) {
		return cursor
	}
	at := *message.DeletedAt
	return &at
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

func (s *Service) messagePage(ctx context.Context, messages []Message, hasMore bool) (MessagePage, error) {
	authors, err := s.resolveAuthors(ctx, messages)
	if err != nil {
		return MessagePage{}, err
	}
	views := make([]MessageView, len(messages))
	for i, message := range messages {
		views[i] = toViewWithAuthor(message, authors[message.AuthorID])
	}
	return MessagePage{Messages: views, HasMore: hasMore}, nil
}

func (s *Service) resolveAuthors(ctx context.Context, messages []Message) (map[string]AuthorView, error) {
	authors := make(map[string]AuthorView, len(messages))
	for _, message := range messages {
		if _, ok := authors[message.AuthorID]; ok {
			continue
		}
		author := AuthorView{UserID: message.AuthorID, Role: message.AuthorRole}
		username, err := s.users.Username(ctx, message.AuthorID)
		switch {
		case errors.Is(err, ErrAuthorNotFound):
			author.Username = "Ex-member"
			author.Deleted = true
		case err != nil:
			return nil, fmt.Errorf("chat: author lookup: %w", err)
		case username == "":
			author.Username = message.AuthorUsername
		default:
			author.Username = username
		}
		authors[message.AuthorID] = author
	}
	return authors, nil
}

func toView(message Message) MessageView {
	return toViewWithAuthor(message, AuthorView{
		UserID:   message.AuthorID,
		Username: message.AuthorUsername,
		Role:     message.AuthorRole,
	})
}

func toViewWithAuthor(message Message, author AuthorView) MessageView {
	text := message.Text
	if message.Deleted {
		text = ""
	}
	return MessageView{
		ID:         message.ID,
		CampaignID: message.CampaignID,
		Author:     author,
		Text:       text,
		CreatedAt:  message.CreatedAt,
		Deleted:    message.Deleted,
	}
}
