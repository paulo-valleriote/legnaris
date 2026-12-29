package realtime

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	sharedjson "legnaris/backend/shared/json"
)

const (
	DefaultConnectionTTL = 15 * time.Minute
	defaultSendBuffer    = 32

	reasonAccountUnavailable = "account unavailable"
	reasonMessageRate        = "message rate limit"
)

var (
	errClientClosed = errors.New("realtime client is closed")
	errSlowConsumer = errors.New("realtime client is too slow")
)

type subscribeResult int

const (
	subscribeAdded subscribeResult = iota + 1
	subscribeRevoked
	subscribeDropped
)

type Option func(*Manager)

func WithNow(now func() time.Time) Option {
	return func(m *Manager) {
		if now != nil {
			m.now = now
		}
	}
}

func WithConnectionTTL(ttl time.Duration) Option {
	return func(m *Manager) {
		if ttl > 0 {
			m.connectionTTL = ttl
		}
	}
}

func WithHeartbeat(interval, timeout time.Duration) Option {
	return func(m *Manager) {
		if interval > 0 {
			m.heartbeatInterval = interval
		}
		if timeout > 0 {
			m.heartbeatTimeout = timeout
		}
	}
}

func WithWriteTimeout(timeout time.Duration) Option {
	return func(m *Manager) {
		if timeout > 0 {
			m.writeTimeout = timeout
		}
	}
}

func WithMaxConnectionsPerUser(max int) Option {
	return func(m *Manager) {
		if max > 0 {
			m.maxPerUser = max
		}
	}
}

func WithMessageLimiter(limiter MessageLimiter) Option {
	return func(m *Manager) {
		if limiter != nil {
			m.messageLimiter = limiter
		}
	}
}

type Manager struct {
	mu      sync.Mutex
	handler Handler

	membership Membership

	clients    map[*Client]struct{}
	byUser     map[string]map[*Client]struct{}
	byCampaign map[string]map[*Client]struct{}
	blocked    map[string]struct{}

	messageLimiter MessageLimiter

	maxPerUser        int
	connectionTTL     time.Duration
	heartbeatInterval time.Duration
	heartbeatTimeout  time.Duration
	writeTimeout      time.Duration
	now               func() time.Time

	closed bool
	wg     sync.WaitGroup
}

func NewManager(membership Membership, opts ...Option) *Manager {
	m := &Manager{
		membership:        membership,
		clients:           map[*Client]struct{}{},
		byUser:            map[string]map[*Client]struct{}{},
		byCampaign:        map[string]map[*Client]struct{}{},
		blocked:           map[string]struct{}{},
		connectionTTL:     DefaultConnectionTTL,
		heartbeatInterval: HeartbeatInterval,
		heartbeatTimeout:  HeartbeatTimeout,
		writeTimeout:      WriteTimeout,
		now:               time.Now,
	}
	for _, opt := range opts {
		opt(m)
	}
	return m
}

func (m *Manager) SetHandler(handler Handler) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.handler = handler
}

func (m *Manager) ConnectionCount(userID string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.byUser[userID])
}

func (m *Manager) Serve(_ context.Context, conn *websocket.Conn, userID string, sessionExpiresAt time.Time) error {
	if conn == nil || userID == "" {
		if conn != nil {
			_ = conn.Close(websocket.StatusPolicyViolation, "missing realtime identity")
		}
		return nil
	}

	clientCtx, cancel := context.WithCancel(context.Background())
	expiresAt := sessionExpiresAt
	if expiresAt.IsZero() {
		expiresAt = m.now().Add(m.connectionTTL)
	}
	client := &Client{
		manager:   m,
		conn:      conn,
		userID:    userID,
		expiresAt: expiresAt,
		send:      make(chan []byte, defaultSendBuffer),
		done:      make(chan struct{}),
		cancel:    cancel,
		subs:      map[string]Member{},
		removals:  map[string]uint64{},
	}

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		cancel()
		_ = conn.Close(websocket.StatusGoingAway, "server shutting down")
		return nil
	}
	if _, blocked := m.blocked[userID]; blocked {
		m.mu.Unlock()
		cancel()
		_ = conn.Close(websocket.StatusPolicyViolation, reasonAccountUnavailable)
		return nil
	}
	if m.maxPerUser > 0 && len(m.byUser[userID]) >= m.maxPerUser {
		m.mu.Unlock()
		cancel()
		_ = conn.Close(CloseConnectionLimit, CodeConnectionLimit)
		return nil
	}
	m.wg.Add(1)
	m.clients[client] = struct{}{}
	if m.byUser[userID] == nil {
		m.byUser[userID] = map[*Client]struct{}{}
	}
	m.byUser[userID][client] = struct{}{}
	m.mu.Unlock()

	defer m.wg.Done()

	conn.SetReadLimit(ReadLimitBytes)
	client.workers.Add(3)
	go client.writeLoop()
	go client.heartbeatLoop()
	go client.expiryLoop()

	_ = client.Send(ReadyEvent{
		Type:             EventReady,
		UserID:           userID,
		SessionExpiresAt: client.expiresAt,
	})

	for {
		messageType, data, err := conn.Read(clientCtx)
		if err != nil {
			break
		}
		if !m.allowMessage(userID) {
			client.close(websocket.StatusPolicyViolation, reasonMessageRate)
			break
		}
		if messageType != websocket.MessageText {
			client.sendError(CodeInvalidMessage, "realtime messages must be text", "", "", 0)
			continue
		}
		var message ClientEnvelope
		if err := sharedjson.DecodeBytes(data, &message); err != nil {
			client.sendError(CodeInvalidMessage, "realtime message is not valid JSON", "", "", 0)
			continue
		}
		client.handle(clientCtx, message)
	}

	client.close(websocket.StatusNormalClosure, "closed")
	client.workers.Wait()
	return nil
}

func (m *Manager) Broadcast(campaignID string, event any) {
	payload, err := json.Marshal(event)
	if err != nil {
		return
	}
	m.BroadcastRaw(campaignID, payload)
}

func (m *Manager) BroadcastSince(campaignID string, event any, since time.Time) {
	payload, err := json.Marshal(event)
	if err != nil {
		return
	}
	m.mu.Lock()
	subscribers := make([]*Client, 0, len(m.byCampaign[campaignID]))
	for client := range m.byCampaign[campaignID] {
		member, ok := client.Member(campaignID)
		if ok && !member.JoinedAt.After(since) {
			subscribers = append(subscribers, client)
		}
	}
	m.mu.Unlock()

	for _, client := range subscribers {
		_ = client.enqueue(payload)
	}
}

func (m *Manager) BroadcastRaw(campaignID string, payload []byte) {
	if campaignID == "" || len(payload) == 0 {
		return
	}
	m.mu.Lock()
	subscribers := make([]*Client, 0, len(m.byCampaign[campaignID]))
	for client := range m.byCampaign[campaignID] {
		subscribers = append(subscribers, client)
	}
	m.mu.Unlock()

	for _, client := range subscribers {
		_ = client.enqueue(payload)
	}
}

func (m *Manager) DisconnectMember(campaignID, userID string) {
	m.mu.Lock()
	var subscribers []*Client
	for client := range m.byUser[userID] {
		client.removals[campaignID]++
		if _, ok := m.byCampaign[campaignID][client]; ok {
			m.dropSubscriptionLocked(client, campaignID)
			subscribers = append(subscribers, client)
		}
	}
	m.mu.Unlock()

	for _, client := range subscribers {
		client.sendMembershipEnded(campaignID)
	}
}

func (m *Manager) DisconnectUser(userID string) {
	if userID == "" {
		return
	}
	m.mu.Lock()
	m.blocked[userID] = struct{}{}
	clients := make([]*Client, 0, len(m.byUser[userID]))
	for client := range m.byUser[userID] {
		clients = append(clients, client)
		client.subsMu.RLock()
		campaignIDs := make([]string, 0, len(client.subs))
		for campaignID := range client.subs {
			campaignIDs = append(campaignIDs, campaignID)
		}
		client.subsMu.RUnlock()
		for _, campaignID := range campaignIDs {
			m.dropSubscriptionLocked(client, campaignID)
		}
	}
	m.mu.Unlock()

	for _, client := range clients {
		go client.close(websocket.StatusPolicyViolation, reasonAccountUnavailable)
	}
}

func (m *Manager) allowMessage(userID string) bool {
	if m.messageLimiter == nil {
		return true
	}
	allowed, _ := m.messageLimiter.Allow(userID, m.now())
	return allowed
}

func (m *Manager) Close() error {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil
	}
	m.closed = true
	clients := make([]*Client, 0, len(m.clients))
	for client := range m.clients {
		clients = append(clients, client)
	}
	m.mu.Unlock()

	var closing sync.WaitGroup
	for _, client := range clients {
		closing.Add(1)
		go func(client *Client) {
			defer closing.Done()
			client.close(websocket.StatusGoingAway, "server shutting down")
		}(client)
	}
	closing.Wait()
	m.wg.Wait()
	return nil
}

func (m *Manager) handlerSnapshot() Handler {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.handler
}

func (m *Manager) removalCount(client *Client, campaignID string) uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	return client.removals[campaignID]
}

func (m *Manager) addSubscription(client *Client, campaignID string, member Member, removals uint64) subscribeResult {
	m.mu.Lock()
	defer m.mu.Unlock()
	if client.removals[campaignID] != removals {
		return subscribeRevoked
	}
	if _, blocked := m.blocked[client.userID]; blocked || m.closed {
		return subscribeDropped
	}
	select {
	case <-client.done:
		return subscribeDropped
	default:
	}
	client.subsMu.Lock()
	client.subs[campaignID] = member
	client.subsMu.Unlock()
	if m.byCampaign[campaignID] == nil {
		m.byCampaign[campaignID] = map[*Client]struct{}{}
	}
	m.byCampaign[campaignID][client] = struct{}{}
	return subscribeAdded
}

func (m *Manager) removeSubscription(client *Client, campaignID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.dropSubscriptionLocked(client, campaignID)
}

func (m *Manager) dropSubscriptionLocked(client *Client, campaignID string) {
	if subscribers := m.byCampaign[campaignID]; subscribers != nil {
		delete(subscribers, client)
		if len(subscribers) == 0 {
			delete(m.byCampaign, campaignID)
		}
	}
	client.subsMu.Lock()
	delete(client.subs, campaignID)
	client.subsMu.Unlock()
}

func (m *Manager) remove(client *Client) {
	client.subsMu.RLock()
	campaignIDs := make([]string, 0, len(client.subs))
	for campaignID := range client.subs {
		campaignIDs = append(campaignIDs, campaignID)
	}
	client.subsMu.RUnlock()

	m.mu.Lock()
	delete(m.clients, client)
	if clients := m.byUser[client.userID]; clients != nil {
		delete(clients, client)
		if len(clients) == 0 {
			delete(m.byUser, client.userID)
		}
	}
	for _, campaignID := range campaignIDs {
		if subscribers := m.byCampaign[campaignID]; subscribers != nil {
			delete(subscribers, client)
			if len(subscribers) == 0 {
				delete(m.byCampaign, campaignID)
			}
		}
	}
	m.mu.Unlock()

	client.subsMu.Lock()
	clear(client.subs)
	client.subsMu.Unlock()
}

type Client struct {
	manager *Manager
	conn    *websocket.Conn

	userID    string
	expiresAt time.Time

	send   chan []byte
	done   chan struct{}
	cancel context.CancelFunc

	closeOnce sync.Once
	workers   sync.WaitGroup

	subsMu sync.RWMutex
	subs   map[string]Member

	removals map[string]uint64
}

func (c *Client) UserID() string {
	return c.userID
}

func (c *Client) Member(campaignID string) (Member, bool) {
	c.subsMu.RLock()
	defer c.subsMu.RUnlock()
	member, ok := c.subs[campaignID]
	return member, ok
}

func (c *Client) Send(event any) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return c.enqueue(payload)
}

func (c *Client) enqueue(payload []byte) error {
	select {
	case <-c.done:
		return errClientClosed
	default:
	}
	select {
	case <-c.done:
		return errClientClosed
	case c.send <- payload:
		return nil
	default:
		c.close(websocket.StatusPolicyViolation, "slow consumer")
		return errSlowConsumer
	}
}

func (c *Client) handle(ctx context.Context, message ClientEnvelope) {
	switch message.Type {
	case ClientPing:
		_ = c.Send(PongEvent{Type: EventPong})
	case ClientSubscribe:
		c.subscribe(ctx, message)
	case ClientUnsubscribe:
		c.unsubscribe(message)
	case ClientSend, ClientResume, ClientDelete:
		handler := c.manager.handlerSnapshot()
		if handler == nil {
			c.sendError(CodeNotImplemented, "realtime chat is not available", message.CampaignID, message.ClientID, 0)
			return
		}
		err := handler.Handle(ctx, c, message)
		if err == nil {
			return
		}
		var clientErr *ClientError
		if errors.As(err, &clientErr) {
			c.sendError(clientErr.Code, clientErr.Message, message.CampaignID, message.ClientID, clientErr.RetryAfter)
			return
		}
		c.sendError(CodeInternal, "realtime request failed", message.CampaignID, message.ClientID, 0)
	default:
		c.sendError(CodeInvalidMessage, "unknown realtime message type", message.CampaignID, message.ClientID, 0)
	}
}

func (c *Client) subscribe(ctx context.Context, message ClientEnvelope) {
	campaignID := strings.TrimSpace(message.CampaignID)
	if campaignID == "" {
		c.sendError(CodeInvalidMessage, "campaign_id is required", "", message.ClientID, 0)
		return
	}
	if c.manager.membership == nil {
		c.sendError(CodeInternal, "realtime membership is unavailable", campaignID, message.ClientID, 0)
		return
	}
	removals := c.manager.removalCount(c, campaignID)
	member, ok, err := c.manager.membership.Lookup(ctx, campaignID, c.userID)
	if err != nil {
		c.sendError(CodeInternal, "realtime membership lookup failed", campaignID, message.ClientID, 0)
		return
	}
	if !ok {
		c.sendError(CodeCampaignNotFound, "campaign not found", campaignID, message.ClientID, 0)
		return
	}
	switch c.manager.addSubscription(c, campaignID, member, removals) {
	case subscribeRevoked:
		c.sendMembershipEnded(campaignID)
		return
	case subscribeDropped:
		return
	}
	_ = c.Send(SubscribedEvent{
		Type:       EventSubscribed,
		CampaignID: campaignID,
		Member:     member,
		SyncedAt:   c.manager.now().UTC(),
	})
}

func (c *Client) sendMembershipEnded(campaignID string) {
	_ = c.Send(UnsubscribedEvent{
		Type:       EventUnsubscribed,
		CampaignID: campaignID,
		Reason:     "membership_ended",
	})
}

func (c *Client) unsubscribe(message ClientEnvelope) {
	campaignID := strings.TrimSpace(message.CampaignID)
	if campaignID == "" {
		c.sendError(CodeInvalidMessage, "campaign_id is required", "", message.ClientID, 0)
		return
	}
	c.manager.removeSubscription(c, campaignID)
	_ = c.Send(UnsubscribedEvent{
		Type:       EventUnsubscribed,
		CampaignID: campaignID,
	})
}

func (c *Client) sendError(code, message, campaignID, clientID string, retryAfter time.Duration) {
	event := ErrorEvent{
		Type:       EventError,
		Code:       code,
		Message:    message,
		CampaignID: campaignID,
		ClientID:   clientID,
	}
	if retryAfter > 0 {
		event.RetryAfterSeconds = int(math.Ceil(retryAfter.Seconds()))
	}
	_ = c.Send(event)
}

func (c *Client) close(code websocket.StatusCode, reason string) {
	c.closeOnce.Do(func() {
		close(c.done)
		_ = c.conn.Close(code, reason)
		c.cancel()
		c.manager.remove(c)
	})
}

func (c *Client) writeLoop() {
	defer c.workers.Done()
	for {
		select {
		case <-c.done:
			return
		case payload := <-c.send:
			ctx, cancel := context.WithTimeout(context.Background(), c.manager.writeTimeout)
			err := c.conn.Write(ctx, websocket.MessageText, payload)
			cancel()
			if err != nil {
				c.close(websocket.StatusInternalError, "write failed")
				return
			}
		}
	}
}

func (c *Client) heartbeatLoop() {
	defer c.workers.Done()
	if c.manager.heartbeatInterval <= 0 {
		return
	}
	ticker := time.NewTicker(c.manager.heartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-c.done:
			return
		case <-ticker.C:
			ctx, cancel := context.WithTimeout(context.Background(), c.manager.heartbeatTimeout)
			err := c.conn.Ping(ctx)
			cancel()
			if err != nil {
				c.close(CloseHeartbeatTimeout, "heartbeat timeout")
				return
			}
		}
	}
}

func (c *Client) expiryLoop() {
	defer c.workers.Done()
	delay := c.expiresAt.Sub(c.manager.now())
	if delay <= 0 {
		c.close(CloseSessionExpired, "session expired")
		return
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-c.done:
		return
	case <-timer.C:
		c.close(CloseSessionExpired, "session expired")
	}
}
