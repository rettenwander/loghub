package broadcaster

import (
	"slices"
	"sync"
)

type Broadcaster[T any] struct {
	channels []chan T
	mu       sync.RWMutex
}

func New[T any]() *Broadcaster[T] {
	return &Broadcaster[T]{
		channels: make([]chan T, 0),
	}
}

func (b *Broadcaster[T]) Subscribe() <-chan T {
	ch := make(chan T, 100)

	b.mu.Lock()
	defer b.mu.Unlock()

	b.channels = append(b.channels, ch)

	return ch
}

func (b *Broadcaster[T]) Unsubscribe(ch <-chan T) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.channels = slices.DeleteFunc(b.channels, func(c chan T) bool {
		if (<-chan T)(c) == ch {
			close(c)
			return true
		}

		return false
	})
}

func (s *Broadcaster[T]) Publish(msg T) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, ch := range s.channels {
		select {
		case ch <- msg:
		default:
		}
	}
}
