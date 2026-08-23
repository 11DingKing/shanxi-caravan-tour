package service

import (
	"context"
	"github.com/11DingKing/shanxi-caravan-tour/internal/domain"
	"sync"
	"time"
)

type EventBus struct {
	mu          sync.RWMutex
	events      []domain.Event
	subscribers map[domain.EventType][]chan domain.Event
}

func NewEventBus() *EventBus {
	return &EventBus{subscribers: map[domain.EventType][]chan domain.Event{}}
}
func (b *EventBus) Publish(ctx context.Context, e domain.Event) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}
	b.mu.Lock()
	e.OccurredAt = time.Now()
	e.Publish()
	b.events = append(b.events, e)
	for _, ch := range b.subscribers[e.Type] {
		select {
		case ch <- e:
		default:
		}
	}
	b.mu.Unlock()
	return nil
}
func (b *EventBus) Subscribe(t domain.EventType) <-chan domain.Event {
	ch := make(chan domain.Event, 8)
	b.mu.Lock()
	b.subscribers[t] = append(b.subscribers[t], ch)
	b.mu.Unlock()
	return ch
}
func (b *EventBus) Events(t domain.EventType) []domain.Event {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := []domain.Event{}
	for _, e := range b.events {
		if e.Type == t {
			out = append(out, e)
		}
	}
	return out
}
func (b *EventBus) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, list := range b.subscribers {
		for _, ch := range list {
			close(ch)
		}
	}
	b.subscribers = map[domain.EventType][]chan domain.Event{}
}
