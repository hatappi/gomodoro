// Package event provides event types and event handling mechanisms
package event

import (
	"slices"
	"sync"
)

// InMemoryBus implements EventBus interface with in-memory event distribution.
type InMemoryBus struct {
	mu            sync.RWMutex
	subscriptions map[*subscription]struct{}
}

// NewInMemoryBus creates and initializes a new InMemoryBus instance.
func NewInMemoryBus() *InMemoryBus {
	return &InMemoryBus{
		subscriptions: make(map[*subscription]struct{}),
	}
}

// Publish sends an event to all subscribers of that event type.
func (b *InMemoryBus) Publish(event EventInfo) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	for sub := range b.subscriptions {
		if slices.Contains(sub.eventTypes, event.GetEventType()) {
			sub.enqueue(event)
		}
	}
}

// SubscribeChannel returns the channel and an unsubscribe function.
func (b *InMemoryBus) SubscribeChannel(eventTypes []EventType) (<-chan interface{}, func()) {
	sub := &subscription{
		eventTypes: slices.Clone(eventTypes),
		wake:       make(chan struct{}, 1),
		done:       make(chan struct{}),
	}

	b.mu.Lock()
	b.subscriptions[sub] = struct{}{}
	b.mu.Unlock()

	ch := make(chan interface{})
	go sub.deliver(ch)

	unsubscribe := sync.OnceFunc(func() {
		b.mu.Lock()
		delete(b.subscriptions, sub)
		b.mu.Unlock()

		close(sub.done)
	})

	return ch, unsubscribe
}

// subscription queues events so that a slow subscriber never blocks the publisher.
type subscription struct {
	eventTypes []EventType

	mu    sync.Mutex
	queue []EventInfo

	wake chan struct{}
	done chan struct{}
}

func (s *subscription) enqueue(event EventInfo) {
	s.mu.Lock()
	s.queue = append(s.queue, event)
	s.mu.Unlock()

	select {
	case s.wake <- struct{}{}:
	default:
		// The delivery goroutine has already been told to check the queue.
	}
}

func (s *subscription) drain() []EventInfo {
	s.mu.Lock()
	defer s.mu.Unlock()

	events := s.queue
	s.queue = nil

	return events
}

// deliver is the only sender on ch, so it can close ch safely.
func (s *subscription) deliver(ch chan<- interface{}) {
	defer close(ch)

	for {
		select {
		case <-s.done:
			return
		case <-s.wake:
		}

		for _, event := range s.drain() {
			select {
			case <-s.done:
				return
			case ch <- event:
			}
		}
	}
}
