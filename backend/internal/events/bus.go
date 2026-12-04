package events

import (
	"context"
	"log"
	"sync"
	"time"
)

// EventType identifies a domain event emitted by application services.
type EventType string

const (
	EventStationCreated EventType = "station.created"
	EventStationUpdated EventType = "station.updated"
	EventStationDeleted EventType = "station.deleted"
)

// Event carries metadata and structured payload for a domain change.
type Event struct {
	Type        EventType
	StationID   uint64
	StationName string
	Summary     string
	Payload     map[string]any
	OccurredAt  time.Time
}

// Handler reacts to an emitted domain event.
type Handler func(ctx context.Context, event Event) error

// Publisher dispatches domain events without exposing subscription management (ISP).
type Publisher interface {
	Publish(ctx context.Context, event Event)
}

// Subscriber registers handlers for specific event types (ISP).
type Subscriber interface {
	Subscribe(eventType EventType, handler Handler)
}

// EventBus combines Publisher and Subscriber contracts.
type EventBus interface {
	Publisher
	Subscriber
}

// InMemoryBus provides thread-safe synchronous in-process event dispatching.
type InMemoryBus struct {
	mu       sync.RWMutex
	handlers map[EventType][]Handler
	logger   *log.Logger
}

// NewInMemoryBus constructs an isolated event bus instance.
func NewInMemoryBus(logger *log.Logger) *InMemoryBus {
	return &InMemoryBus{
		handlers: make(map[EventType][]Handler),
		logger:   logger,
	}
}

// Subscribe attaches a handler to the specified event type.
func (b *InMemoryBus) Subscribe(eventType EventType, handler Handler) {
	if handler == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[eventType] = append(b.handlers[eventType], handler)
}

// Publish dispatches an event to all registered handlers, isolating handler failures.
func (b *InMemoryBus) Publish(ctx context.Context, event Event) {
	if event.OccurredAt.IsZero() {
		event.OccurredAt = time.Now().UTC()
	}

	b.mu.RLock()
	registered := append([]Handler(nil), b.handlers[event.Type]...)
	b.mu.RUnlock()

	for _, handler := range registered {
		if err := handler(ctx, event); err != nil && b.logger != nil {
			b.logger.Printf("event handler error [%s]: %v", event.Type, err)
		}
	}
}
