package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"legnaris/backend/internal/funnel"
	"legnaris/backend/shared/logger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testWait = 5 * time.Second

type closeSignalListener struct {
	net.Listener
	once   sync.Once
	closed chan struct{}
}

func (l *closeSignalListener) Close() error {
	err := l.Listener.Close()
	l.once.Do(func() { close(l.closed) })
	return err
}

type serveHandle struct {
	url    string
	cancel context.CancelFunc
	result chan error
	closed <-chan struct{}
}

func startServe(t *testing.T, handler http.Handler, timeout time.Duration) *serveHandle {
	t.Helper()

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	signaled := &closeSignalListener{Listener: ln, closed: make(chan struct{})}

	h := &serveHandle{
		url:    "http://" + ln.Addr().String(),
		cancel: cancel,
		result: make(chan error, 1),
		closed: signaled.closed,
	}
	go func() { h.result <- serve(ctx, handler, signaled, timeout) }()
	return h
}

func (h *serveHandle) wait(t *testing.T) error {
	t.Helper()
	select {
	case err := <-h.result:
		return err
	case <-time.After(testWait):
		t.Fatal("serve did not return in time")
		return nil
	}
}

func (h *serveHandle) waitClosed(t *testing.T) {
	t.Helper()
	select {
	case <-h.closed:
	case <-time.After(testWait):
		t.Fatal("the listener did not close in time")
	}
}

type blockingStore struct {
	started chan struct{}
	release chan struct{}
}

func (s *blockingStore) Stats(context.Context) (funnel.Stats, error) {
	close(s.started)
	<-s.release
	return funnel.Stats{}, nil
}

type noopObserver struct{}

func (noopObserver) FunnelStats(funnel.Stats) {}

func TestStartFunnelRefresherWaitsForTheRunToReturn(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	store := &blockingStore{started: make(chan struct{}), release: make(chan struct{})}
	refresher := funnel.NewRefresher(store, noopObserver{}, logger.NewLogger(0), time.Hour)

	stop := startFunnelRefresher(ctx, refresher, logger.NewLogger(0))
	<-store.started
	cancel()

	stopped := make(chan struct{})
	go func() { stop(); close(stopped) }()

	select {
	case <-stopped:
		t.Fatal("the stop function returned before the refresher finished")
	case <-time.After(20 * time.Millisecond):
	}

	close(store.release)
	select {
	case <-stopped:
	case <-time.After(testWait):
		t.Fatal("the stop function did not return after the refresher finished")
	}
}

func get(t *testing.T, url string) (int, error) {
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: testWait}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	return resp.StatusCode, nil
}

func blockingHandler(started chan<- struct{}, release <-chan struct{}) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		started <- struct{}{}
		<-release
		w.WriteHeader(http.StatusOK)
	})
}

func TestServe(t *testing.T) {
	t.Run("Happy path: an in-flight request completes after the context is cancelled", func(t *testing.T) {
		started, release := make(chan struct{}, 1), make(chan struct{})
		h := startServe(t, blockingHandler(started, release), testWait)

		status := make(chan int, 1)
		go func() {
			code, _ := get(t, h.url)
			status <- code
		}()
		<-started

		h.cancel()
		close(release)

		assert.Equal(t, http.StatusOK, <-status)
		assert.NoError(t, h.wait(t))
	})

	t.Run("Edge: a new connection is refused once shutdown has begun", func(t *testing.T) {
		started, release := make(chan struct{}, 1), make(chan struct{})
		h := startServe(t, blockingHandler(started, release), testWait)

		go func() { _, _ = get(t, h.url) }()
		<-started

		h.cancel()
		h.waitClosed(t)

		_, err := get(t, h.url)
		require.Error(t, err)

		close(release)
		assert.NoError(t, h.wait(t))
	})

	t.Run("Edge: an idle server returns nil as soon as the context is cancelled", func(t *testing.T) {
		h := startServe(t, http.NotFoundHandler(), testWait)

		h.cancel()

		assert.NoError(t, h.wait(t))
	})

	t.Run("Edge: a context cancelled before serving starts still shuts down cleanly", func(t *testing.T) {
		ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
		require.NoError(t, err)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		assert.NoError(t, serve(ctx, http.NotFoundHandler(), ln, testWait))
	})

	t.Run("Error: a request outliving the timeout is forced closed and serve fails", func(t *testing.T) {
		started, release := make(chan struct{}, 1), make(chan struct{})
		t.Cleanup(func() { close(release) })
		h := startServe(t, blockingHandler(started, release), 50*time.Millisecond)

		clientErr := make(chan error, 1)
		go func() {
			_, err := get(t, h.url)
			clientErr <- err
		}()
		<-started

		h.cancel()

		require.ErrorIs(t, h.wait(t), context.DeadlineExceeded)
		assert.Error(t, <-clientErr)
	})

	t.Run("Error: a closed listener makes serve fail without waiting for the context", func(t *testing.T) {
		ln, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
		require.NoError(t, err)
		require.NoError(t, ln.Close())

		assert.Error(t, serve(context.Background(), http.NotFoundHandler(), ln, testWait))
	})
}

type errorRecorder struct {
	logger.StructuredLogger
	messages []string
}

func (r *errorRecorder) Error(_ context.Context, msg string, _ ...logger.Attribute) {
	r.messages = append(r.messages, msg)
}

type fakeCloser struct {
	closed int
	err    error
}

func (f *fakeCloser) Close() error {
	f.closed++
	return f.err
}

func TestClosePublisher(t *testing.T) {
	for _, tc := range []struct {
		name   string
		err    error
		logged []string
	}{
		{name: "Happy path: the publisher is closed once"},
		{name: "Error: a close failure is logged, not returned", err: errors.New("down"), logged: []string{"close"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			publisher := &fakeCloser{err: tc.err}

			log := &errorRecorder{}

			closePublisher(context.Background(), log, publisher, "close")

			assert.Equal(t, 1, publisher.closed)
			assert.Equal(t, tc.logged, log.messages)
		})
	}
}
