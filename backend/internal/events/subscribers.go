package events

import (
	"context"
	"encoding/json"
	"sync"
)

// AuditWriter defines the minimal persistence contract needed by AuditLogSubscriber (ISP).
type AuditWriter interface {
	SaveEvent(ctx context.Context, eventType string, stationID *uint64, stationName, summary string, payloadJSON []byte) error
}

// AuditLogSubscriber persists incoming domain events into the audit log store.
type AuditLogSubscriber struct {
	writer AuditWriter
}

// NewAuditLogSubscriber creates an AuditLogSubscriber with injected AuditWriter dependency.
func NewAuditLogSubscriber(writer AuditWriter) *AuditLogSubscriber {
	return &AuditLogSubscriber{writer: writer}
}

// Register attaches the subscriber to all station lifecycle events.
func (s *AuditLogSubscriber) Register(sub Subscriber) {
	for _, evType := range []EventType{EventStationCreated, EventStationUpdated, EventStationDeleted} {
		sub.Subscribe(evType, s.Handle)
	}
}

// Handle serializes the event payload and delegates storage to AuditWriter.
func (s *AuditLogSubscriber) Handle(ctx context.Context, event Event) error {
	payloadMap := event.Payload
	if payloadMap == nil {
		payloadMap = map[string]any{}
	}
	raw, err := json.Marshal(payloadMap)
	if err != nil {
		return err
	}

	var stationID *uint64
	if event.StationID > 0 {
		id := event.StationID
		stationID = &id
	}
	return s.writer.SaveEvent(ctx, string(event.Type), stationID, event.StationName, event.Summary, raw)
}

// MetricsSnapshot summarizes runtime event counters.
type MetricsSnapshot struct {
	CreatedCount uint64 `json:"created_count"`
	UpdatedCount uint64 `json:"updated_count"`
	DeletedCount uint64 `json:"deleted_count"`
	TotalEvents  uint64 `json:"total_events"`
}

// MetricsSubscriber aggregates live operation statistics via the EventBus.
type MetricsSubscriber struct {
	mu      sync.RWMutex
	created uint64
	updated uint64
	deleted uint64
}

// NewMetricsSubscriber constructs a thread-safe metrics aggregator.
func NewMetricsSubscriber() *MetricsSubscriber {
	return &MetricsSubscriber{}
}

// Register subscribes the metrics listener to station lifecycle events.
func (m *MetricsSubscriber) Register(sub Subscriber) {
	for _, evType := range []EventType{EventStationCreated, EventStationUpdated, EventStationDeleted} {
		sub.Subscribe(evType, m.Handle)
	}
}

// Handle increments counters matching the received event type.
func (m *MetricsSubscriber) Handle(_ context.Context, event Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	switch event.Type {
	case EventStationCreated:
		m.created++
	case EventStationUpdated:
		m.updated++
	case EventStationDeleted:
		m.deleted++
	}
	return nil
}

// Snapshot returns a consistent copy of accumulated counters.
func (m *MetricsSubscriber) Snapshot() MetricsSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()

	return MetricsSnapshot{
		CreatedCount: m.created,
		UpdatedCount: m.updated,
		DeletedCount: m.deleted,
		TotalEvents:  m.created + m.updated + m.deleted,
	}
}
