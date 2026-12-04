package dbtest

import (
	"context"
	"sync"
)

type processState[T any] struct {
	mu      sync.Mutex
	value   T
	ready   bool
	err     error
	pending chan struct{}
}

func (s *processState[T]) get(ctx context.Context, establish func(context.Context) (T, error)) (T, error) {
	var zero T
	for {
		s.mu.Lock()
		if s.ready {
			value := s.value
			s.mu.Unlock()
			return value, nil
		}
		if s.err != nil {
			err := s.err
			s.mu.Unlock()
			return zero, err
		}
		if s.pending == nil {
			s.pending = make(chan struct{})
			s.mu.Unlock()

			value, err := establish(ctx)

			s.mu.Lock()
			if err != nil && ctx.Err() != nil {
				s.err = nil
				s.value = zero
				s.ready = false
			} else if err != nil {
				s.err = err
			} else {
				s.value = value
				s.ready = true
			}
			close(s.pending)
			s.pending = nil
			s.mu.Unlock()
			if err != nil {
				return zero, err
			}
			return value, nil
		}
		pending := s.pending
		s.mu.Unlock()

		select {
		case <-pending:
		case <-ctx.Done():
			return zero, ctx.Err()
		}
	}
}
