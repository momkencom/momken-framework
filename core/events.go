package core

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
)

type Event struct {
	Name    string
	Payload any
}

type EventHandler func(context.Context, Event) error

type EventSubscription struct {
	ID       uint64
	Event    string
	Priority int
}

type eventSubscriber struct {
	EventSubscription
	handler EventHandler
	order   uint64
}

// EventDispatcher delivers events synchronously to a stable snapshot of subscribers.
// Higher priorities run first; equal priorities preserve registration order.
type EventDispatcher struct {
	mu          sync.RWMutex
	subscribers map[string][]eventSubscriber
	nextID      atomic.Uint64
}

func NewEventDispatcher() *EventDispatcher {
	return &EventDispatcher{subscribers: make(map[string][]eventSubscriber)}
}

func (d *EventDispatcher) Subscribe(event string, priority int, handler EventHandler) (EventSubscription, error) {
	if event == "" {
		return EventSubscription{}, fmt.Errorf("event name is required")
	}
	if handler == nil {
		return EventSubscription{}, fmt.Errorf("event handler cannot be nil")
	}
	id := d.nextID.Add(1)
	sub := eventSubscriber{
		EventSubscription: EventSubscription{ID: id, Event: event, Priority: priority},
		handler: handler,
		order: id,
	}
	d.mu.Lock()
	d.subscribers[event] = append(d.subscribers[event], sub)
	sort.SliceStable(d.subscribers[event], func(i, j int) bool {
		return d.subscribers[event][i].Priority > d.subscribers[event][j].Priority
	})
	d.mu.Unlock()
	return sub.EventSubscription, nil
}

func (d *EventDispatcher) Unsubscribe(subscription EventSubscription) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	items := d.subscribers[subscription.Event]
	for i, item := range items {
		if item.ID == subscription.ID {
			d.subscribers[subscription.Event] = append(items[:i], items[i+1:]...)
			return true
		}
	}
	return false
}

func (d *EventDispatcher) Publish(ctx context.Context, event Event) error {
	if event.Name == "" {
		return fmt.Errorf("event name is required")
	}
	d.mu.RLock()
	items := append([]eventSubscriber(nil), d.subscribers[event.Name]...)
	d.mu.RUnlock()
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := item.handler(ctx, event); err != nil {
			return fmt.Errorf("event %q subscriber %d: %w", event.Name, item.ID, err)
		}
	}
	return nil
}
