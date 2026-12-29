package aggregates_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"legnaris/backend/internal/analytics/aggregates"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeStore struct {
	mu     sync.Mutex
	calls  int
	last   aggregates.Request
	result any
	err    error
}

func (f *fakeStore) Query(_ context.Context, request aggregates.Request) (any, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.last = request
	if f.err != nil {
		return nil, f.err
	}
	if f.result != nil {
		return f.result, nil
	}
	return map[string]any{"question": string(request.Question), "window": string(request.Window)}, nil
}

func (f *fakeStore) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func (f *fakeStore) lastRequest() aggregates.Request {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.last
}

func fixedNow() time.Time {
	return time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
}

func newHandler(store aggregates.Querier, options aggregates.Options) *aggregates.Handler {
	if options.Token == "" {
		options.Token = "test-token"
	}
	if options.Now == nil {
		options.Now = fixedNow
	}
	return aggregates.NewHandler(store, options)
}

func performRequest(t *testing.T, handler http.Handler, method, path, token string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequestWithContext(context.Background(), method, path, nil)
	if token != "" {
		request.Header.Set(aggregates.TokenHeader, token)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestHandlerQuestions(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantWindow aggregates.Window
		wantPlan   string
	}{
		{name: "Happy path: activation defaults to 24h", path: "/internal/analytics/activation", wantWindow: aggregates.Window24h},
		{name: "Happy path: activation accepts 7d and a plan", path: "/internal/analytics/activation?window=7d&plan=paid", wantWindow: aggregates.Window7d, wantPlan: "paid"},
		{name: "Happy path: adoption defaults to 7d", path: "/internal/analytics/adoption", wantWindow: aggregates.Window7d},
		{name: "Happy path: adoption accepts 28d", path: "/internal/analytics/adoption?window=28d", wantWindow: aggregates.Window28d},
		{name: "Happy path: generation accepts 28d", path: "/internal/analytics/generation?window=28d", wantWindow: aggregates.Window28d},
		{name: "Happy path: quota accepts a plan", path: "/internal/analytics/quota?plan=free", wantWindow: aggregates.Window7d, wantPlan: "free"},
		{name: "Happy path: retention is fixed at 12 months", path: "/internal/analytics/retention", wantWindow: aggregates.WindowRetention},
		{name: "Edge: retention ignores a valid window", path: "/internal/analytics/retention?window=7d", wantWindow: aggregates.WindowRetention},
		{name: "Edge: retention accepts its own window label", path: "/internal/analytics/retention?window=12mo", wantWindow: aggregates.WindowRetention},
		{name: "Happy path: campaign accepts 28d", path: "/internal/analytics/campaign?window=28d", wantWindow: aggregates.Window28d},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := &fakeStore{}
			handler := newHandler(store, aggregates.Options{})
			recorder := performRequest(t, handler, http.MethodGet, test.path, "test-token")

			require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
			assert.Equal(t, "application/json", recorder.Header().Get("Content-Type"))
			assert.Equal(t, test.wantWindow, store.lastRequest().Window)
			assert.Equal(t, test.wantPlan, store.lastRequest().Plan)
		})
	}
}

func TestHandlerAuthentication(t *testing.T) {
	tests := []struct {
		name       string
		emptyToken bool
		sent       string
		wantStatus int
	}{
		{name: "Error: empty configuration disables the endpoint", emptyToken: true, sent: "anything", wantStatus: http.StatusNotFound},
		{name: "Error: a missing token is not found", sent: "", wantStatus: http.StatusNotFound},
		{name: "Error: a wrong token is not found", sent: "wrong", wantStatus: http.StatusNotFound},
		{name: "Happy path: the configured token is accepted", sent: "test-token", wantStatus: http.StatusOK},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := &fakeStore{}
			var handler *aggregates.Handler
			if test.emptyToken {
				handler = aggregates.NewHandler(store, aggregates.Options{Token: ""})
			} else {
				handler = newHandler(store, aggregates.Options{Token: "test-token"})
			}
			recorder := performRequest(t, handler, http.MethodGet, "/internal/analytics/activation", test.sent)

			assert.Equal(t, test.wantStatus, recorder.Code)
			if test.wantStatus == http.StatusNotFound {
				assert.Zero(t, store.callCount())
				assert.Equal(t, "404 page not found\n", recorder.Body.String())
			}
		})
	}
}

func TestHandlerRejectsInvalidParameters(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{name: "Error: activation rejects an unsupported window", path: "/internal/analytics/activation?window=30d"},
		{name: "Error: adoption rejects the 24h window", path: "/internal/analytics/adoption?window=24h"},
		{name: "Error: generation rejects a plan filter", path: "/internal/analytics/generation?plan=free"},
		{name: "Error: retention rejects a plan filter", path: "/internal/analytics/retention?plan=free"},
		{name: "Error: quota rejects an unknown plan", path: "/internal/analytics/quota?plan=enterprise"},
		{name: "Error: activation rejects an arbitrary query", path: "/internal/analytics/activation?query=users"},
		{name: "Error: campaign rejects a collection", path: "/internal/analytics/campaign?collection=users"},
		{name: "Error: a repeated window is refused", path: "/internal/analytics/activation?window=7d&window=28d"},
		{name: "Error: an empty plan is refused", path: "/internal/analytics/activation?plan="},
		{name: "Error: an unknown question is not found", path: "/internal/analytics/secrets"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := &fakeStore{}
			handler := newHandler(store, aggregates.Options{})
			recorder := performRequest(t, handler, http.MethodGet, test.path, "test-token")

			want := http.StatusBadRequest
			if strings.Contains(test.name, "unknown question") {
				want = http.StatusNotFound
			}
			assert.Equal(t, want, recorder.Code)
			assert.Zero(t, store.callCount())
		})
	}
}

func TestHandlerMethod(t *testing.T) {
	t.Run("Error: a non-GET request is refused without a query", func(t *testing.T) {
		store := &fakeStore{}
		handler := newHandler(store, aggregates.Options{})
		recorder := performRequest(t, handler, http.MethodPost, "/internal/analytics/activation", "test-token")

		assert.Equal(t, http.StatusMethodNotAllowed, recorder.Code)
		assert.Equal(t, http.MethodGet, recorder.Header().Get("Allow"))
		assert.Zero(t, store.callCount())
	})
}

func TestHandlerRateLimit(t *testing.T) {
	t.Run("Happy path: the own limiter answers 429 with Retry-After", func(t *testing.T) {
		store := &fakeStore{}
		handler := newHandler(store, aggregates.Options{RateLimit: 2, RateWindow: time.Minute})

		assert.Equal(t, http.StatusOK, performRequest(t, handler, http.MethodGet, "/internal/analytics/adoption", "test-token").Code)
		assert.Equal(t, http.StatusOK, performRequest(t, handler, http.MethodGet, "/internal/analytics/adoption", "test-token").Code)
		recorder := performRequest(t, handler, http.MethodGet, "/internal/analytics/adoption", "test-token")

		assert.Equal(t, http.StatusTooManyRequests, recorder.Code)
		assert.Equal(t, "60", recorder.Header().Get("Retry-After"))
	})
}

func TestHandlerCache(t *testing.T) {
	t.Run("Happy path: a response is cached for 60 seconds and refreshed after that", func(t *testing.T) {
		current := fixedNow()
		store := &fakeStore{result: map[string]any{"question": "adoption", "window": "7d", "total": map[string]any{"accounts": 5}}}
		handler := newHandler(store, aggregates.Options{Now: func() time.Time { return current }})

		first := performRequest(t, handler, http.MethodGet, "/internal/analytics/adoption", "test-token")
		require.Equal(t, http.StatusOK, first.Code)
		store.result = map[string]any{"question": "adoption", "window": "7d", "total": map[string]any{"accounts": 9}}

		second := performRequest(t, handler, http.MethodGet, "/internal/analytics/adoption", "test-token")
		assert.Equal(t, first.Body.String(), second.Body.String())
		assert.Equal(t, 1, store.callCount())

		current = current.Add(61 * time.Second)
		third := performRequest(t, handler, http.MethodGet, "/internal/analytics/adoption", "test-token")
		assert.NotEqual(t, first.Body.String(), third.Body.String())
		assert.Equal(t, 2, store.callCount())
	})
}

func TestHandlerError(t *testing.T) {
	t.Run("Error: a store failure is generic and does not leak the database error", func(t *testing.T) {
		store := &fakeStore{err: errors.New("mongo: secret@example.com")}
		handler := newHandler(store, aggregates.Options{})
		recorder := performRequest(t, handler, http.MethodGet, "/internal/analytics/activation", "test-token")

		assert.Equal(t, http.StatusInternalServerError, recorder.Code)
		assert.NotContains(t, recorder.Body.String(), "secret")
		assert.NotContains(t, recorder.Body.String(), "mongo")
		assert.Equal(t, "application/json", recorder.Header().Get("Content-Type"))

		var body map[string]any
		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
		assert.Equal(t, "request failed", body["error"])
	})
}

func performRequestFrom(t *testing.T, handler http.Handler, remoteAddr, token string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/internal/analytics/adoption", nil)
	request.RemoteAddr = remoteAddr
	if token != "" {
		request.Header.Set(aggregates.TokenHeader, token)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestHandlerFailedTokenLimit(t *testing.T) {
	const attacker = "10.0.0.1:40000"
	const failures = 10

	exhaust := func(t *testing.T, handler http.Handler, token string) {
		t.Helper()
		for range failures {
			require.Equal(t, http.StatusNotFound, performRequestFrom(t, handler, attacker, token).Code)
		}
	}

	tests := []struct {
		name       string
		tried      string
		remoteAddr string
		sent       string
		wantStatus int
	}{
		{name: "Error: repeated wrong tokens are throttled", tried: "wrong", remoteAddr: attacker, sent: "wrong", wantStatus: http.StatusTooManyRequests},
		{name: "Error: repeated missing tokens are throttled", tried: "", remoteAddr: attacker, sent: "", wantStatus: http.StatusTooManyRequests},
		{name: "Error: a throttled address is refused even with the right token", tried: "wrong", remoteAddr: attacker, sent: "test-token", wantStatus: http.StatusTooManyRequests},
		{name: "Edge: a new source port does not reset the limit", tried: "wrong", remoteAddr: "10.0.0.1:40001", sent: "wrong", wantStatus: http.StatusTooManyRequests},
		{name: "Edge: another address keeps its access", tried: "wrong", remoteAddr: "10.0.0.2:40000", sent: "test-token", wantStatus: http.StatusOK},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			handler := newHandler(&fakeStore{}, aggregates.Options{})
			exhaust(t, handler, test.tried)

			recorder := performRequestFrom(t, handler, test.remoteAddr, test.sent)

			assert.Equal(t, test.wantStatus, recorder.Code)
			if test.wantStatus == http.StatusTooManyRequests {
				assert.Equal(t, "60", recorder.Header().Get("Retry-After"))
			}
		})
	}

	t.Run("Edge: a concurrent burst compares no more tokens than the limit", func(t *testing.T) {
		const burst = 500
		handler := newHandler(&fakeStore{}, aggregates.Options{})
		codes := make([]int, burst)
		start := make(chan struct{})
		var wait sync.WaitGroup
		for i := range codes {
			wait.Go(func() {
				<-start
				codes[i] = performRequestFrom(t, handler, attacker, "wrong").Code
			})
		}
		close(start)
		wait.Wait()

		seen := map[int]int{}
		for _, code := range codes {
			seen[code]++
		}
		assert.Equal(t, map[int]int{http.StatusNotFound: failures, http.StatusTooManyRequests: burst - failures}, seen)
	})

	t.Run("Edge: a disabled endpoint never throttles", func(t *testing.T) {
		handler := aggregates.NewHandler(&fakeStore{}, aggregates.Options{Token: ""})

		for range failures + 1 {
			require.Equal(t, http.StatusNotFound, performRequestFrom(t, handler, attacker, "wrong").Code)
		}
	})

	t.Run("Edge: the limit frees after the window", func(t *testing.T) {
		now := fixedNow()
		handler := newHandler(&fakeStore{}, aggregates.Options{Now: func() time.Time { return now }})
		exhaust(t, handler, "wrong")

		now = now.Add(time.Minute + time.Second)

		assert.Equal(t, http.StatusOK, performRequestFrom(t, handler, attacker, "test-token").Code)
	})

	t.Run("Edge: accepted requests do not count as failures", func(t *testing.T) {
		handler := newHandler(&fakeStore{}, aggregates.Options{})

		for range failures + 1 {
			require.Equal(t, http.StatusOK, performRequestFrom(t, handler, attacker, "test-token").Code)
		}
	})
}
