package events

import (
	"context"
	"errors"
	"io"
	"log"
	"testing"
)

func TestInMemoryBus_PublishAndIsolateErrors(t *testing.T) {
	logger := log.New(io.Discard, "", 0)
	bus := NewInMemoryBus(logger)

	var received []string
	bus.Subscribe(EventStationCreated, func(_ context.Context, ev Event) error {
		return errors.New("simulated failure")
	})
	bus.Subscribe(EventStationCreated, func(_ context.Context, ev Event) error {
		received = append(received, ev.StationName)
		return nil
	})

	bus.Publish(context.Background(), Event{
		Type:        EventStationCreated,
		StationID:   10,
		StationName: "АГЗС Тест",
	})

	if len(received) != 1 || received[0] != "АГЗС Тест" {
		t.Fatalf("expected second handler to run despite first error, got %+v", received)
	}
}

type stubAuditWriter struct {
	calls int
	last  string
}

func (s *stubAuditWriter) SaveEvent(_ context.Context, eventType string, _ *uint64, stationName, _ string, _ []byte) error {
	s.calls++
	s.last = eventType + ":" + stationName
	return nil
}

func TestSubscribers_AuditAndMetrics(t *testing.T) {
	bus := NewInMemoryBus(nil)
	writer := &stubAuditWriter{}
	auditSub := NewAuditLogSubscriber(writer)
	metricsSub := NewMetricsSubscriber()

	auditSub.Register(bus)
	metricsSub.Register(bus)

	bus.Publish(context.Background(), Event{Type: EventStationCreated, StationID: 1, StationName: "S1"})
	bus.Publish(context.Background(), Event{Type: EventStationUpdated, StationID: 1, StationName: "S1"})
	bus.Publish(context.Background(), Event{Type: EventStationDeleted, StationID: 1, StationName: "S1"})

	if writer.calls != 3 || writer.last != "station.deleted:S1" {
		t.Fatalf("unexpected audit writer state: %+v", writer)
	}
	snap := metricsSub.Snapshot()
	if snap.CreatedCount != 1 || snap.UpdatedCount != 1 || snap.DeletedCount != 1 || snap.TotalEvents != 3 {
		t.Fatalf("unexpected metrics snapshot: %+v", snap)
	}
}
