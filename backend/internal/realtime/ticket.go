package realtime

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"sync"
	"time"
)

const ticketBytes = 32

type Ticket struct {
	Value     string    `json:"ticket"`
	ExpiresAt time.Time `json:"expires_at"`
}

type ticketEntry struct {
	userID           string
	expiresAt        time.Time
	sessionExpiresAt time.Time
}

type TicketStore struct {
	mu      sync.Mutex
	ttl     time.Duration
	now     func() time.Time
	tickets map[[sha256.Size]byte]ticketEntry
}

func NewTicketStore(ttl time.Duration, now func() time.Time) *TicketStore {
	if ttl <= 0 {
		ttl = TicketTTL
	}
	if now == nil {
		now = time.Now
	}
	return &TicketStore{
		ttl:     ttl,
		now:     now,
		tickets: map[[sha256.Size]byte]ticketEntry{},
	}
}

func (s *TicketStore) Issue(userID string) (Ticket, error) {
	return s.IssueFor(userID, time.Time{})
}

func (s *TicketStore) IssueFor(userID string, sessionExpiresAt time.Time) (Ticket, error) {
	if userID == "" {
		return Ticket{}, fmt.Errorf("realtime ticket: user id is required")
	}
	raw := make([]byte, ticketBytes)
	if _, err := rand.Read(raw); err != nil {
		return Ticket{}, fmt.Errorf("realtime ticket: generate: %w", err)
	}
	value := base64.RawURLEncoding.EncodeToString(raw)
	now := s.now()
	expiresAt := now.Add(s.ttl)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.dropExpired(now)
	s.tickets[sha256.Sum256([]byte(value))] = ticketEntry{userID: userID, expiresAt: expiresAt, sessionExpiresAt: sessionExpiresAt}
	return Ticket{Value: value, ExpiresAt: expiresAt}, nil
}

func (s *TicketStore) Consume(value string) (string, time.Time, bool) {
	raw, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil || len(raw) != ticketBytes {
		return "", time.Time{}, false
	}
	key := sha256.Sum256([]byte(value))
	now := s.now()

	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.tickets[key]
	if !ok {
		return "", time.Time{}, false
	}
	delete(s.tickets, key)
	if !entry.expiresAt.After(now) {
		return "", time.Time{}, false
	}
	return entry.userID, entry.sessionExpiresAt, true
}

func (s *TicketStore) dropExpired(now time.Time) {
	for key, entry := range s.tickets {
		if !entry.expiresAt.After(now) {
			delete(s.tickets, key)
		}
	}
}
