package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"gas-stations-backend/internal/domain"
	"gas-stations-backend/internal/events"
)

type mockStationRepo struct {
	items  map[uint64]domain.GasStation
	nextID uint64
}

func newMockStationRepo() *mockStationRepo {
	return &mockStationRepo{
		items:  make(map[uint64]domain.GasStation),
		nextID: 1,
	}
}

func (m *mockStationRepo) Ping(_ context.Context) error { return nil }

func (m *mockStationRepo) List(_ context.Context, _ domain.StationFilter) ([]domain.GasStation, error) {
	res := make([]domain.GasStation, 0, len(m.items))
	for _, item := range m.items {
		res = append(res, item)
	}
	return res, nil
}

func (m *mockStationRepo) GetByID(_ context.Context, id uint64) (domain.GasStation, error) {
	st, ok := m.items[id]
	if !ok {
		return domain.GasStation{}, domain.ErrNotFound
	}
	return st, nil
}

func (m *mockStationRepo) Create(_ context.Context, in domain.StationInput) (domain.GasStation, error) {
	id := m.nextID
	m.nextID++
	st := domain.GasStation{
		ID:           id,
		Name:         in.Name,
		FuelType:     in.FuelType,
		Latitude:     in.Latitude,
		Longitude:    in.Longitude,
		Address:      in.Address,
		WorkingHours: in.WorkingHours,
		Phone:        in.Phone,
		Price:        in.Price,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	m.items[id] = st
	return st, nil
}

func (m *mockStationRepo) Update(_ context.Context, id uint64, in domain.StationInput) (domain.GasStation, error) {
	existing, ok := m.items[id]
	if !ok {
		return domain.GasStation{}, domain.ErrNotFound
	}
	existing.Name = in.Name
	existing.FuelType = in.FuelType
	existing.Latitude = in.Latitude
	existing.Longitude = in.Longitude
	existing.Address = in.Address
	existing.WorkingHours = in.WorkingHours
	existing.Phone = in.Phone
	existing.Price = in.Price
	m.items[id] = existing
	return existing, nil
}

func (m *mockStationRepo) Delete(_ context.Context, id uint64) error {
	if _, ok := m.items[id]; !ok {
		return domain.ErrNotFound
	}
	delete(m.items, id)
	return nil
}

type spyEventRepo struct {
	records []domain.StationEventRecord
}

func (s *spyEventRepo) SaveEvent(_ context.Context, eventType string, stationID *uint64, stationName, summary string, _ []byte) error {
	s.records = append(s.records, domain.StationEventRecord{
		ID:          uint64(len(s.records) + 1),
		EventType:   eventType,
		StationID:   stationID,
		StationName: stationName,
		Summary:     summary,
		OccurredAt:  time.Now(),
	})
	return nil
}

func (s *spyEventRepo) ListRecent(_ context.Context, _ int) ([]domain.StationEventRecord, error) {
	return s.records, nil
}

func sampleInput() domain.StationInput {
	return domain.StationInput{
		Name:         "АГЗС «Тест»",
		FuelType:     "Пропан-бутан (СУГ)",
		Latitude:     48.485,
		Longitude:    135.080,
		Address:      "г. Хабаровск, ул. Ленина, 42",
		WorkingHours: "08:00 – 22:00",
		Phone:        "+7 (4212) 40-00-01",
		Price:        29.90,
	}
}

func TestStationService_CRUDAndEvents(t *testing.T) {
	repo := newMockStationRepo()
	eventRepo := &spyEventRepo{}
	bus := events.NewInMemoryBus(nil)
	auditSub := events.NewAuditLogSubscriber(eventRepo)
	metricsSub := events.NewMetricsSubscriber()
	auditSub.Register(bus)
	metricsSub.Register(bus)

	svc := NewStationService(repo, eventRepo, bus, metricsSub)
	ctx := context.Background()

	created, err := svc.CreateStation(ctx, sampleInput())
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if created.ID != 1 {
		t.Fatalf("expected ID 1, got %d", created.ID)
	}

	upd := sampleInput()
	upd.Price = 31.20
	updated, err := svc.UpdateStation(ctx, 1, upd)
	if err != nil || updated.Price != 31.20 {
		t.Fatalf("update failed: %v, price=%v", err, updated.Price)
	}

	if err := svc.DeleteStation(ctx, 1); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	activity, err := svc.GetActivity(ctx, 10)
	if err != nil {
		t.Fatalf("get activity failed: %v", err)
	}
	if len(activity.Events) != 3 {
		t.Fatalf("expected 3 events persisted, got %d", len(activity.Events))
	}
	if activity.Metrics.TotalEvents != 3 || activity.Metrics.CreatedCount != 1 || activity.Metrics.UpdatedCount != 1 || activity.Metrics.DeletedCount != 1 {
		t.Fatalf("unexpected metrics: %+v", activity.Metrics)
	}
}

func TestStationService_RejectsInvalidInputWithoutEvents(t *testing.T) {
	repo := newMockStationRepo()
	eventRepo := &spyEventRepo{}
	bus := events.NewInMemoryBus(nil)
	metricsSub := events.NewMetricsSubscriber()
	metricsSub.Register(bus)

	svc := NewStationService(repo, eventRepo, bus, metricsSub)
	invalid := sampleInput()
	invalid.Price = 0

	_, err := svc.CreateStation(context.Background(), invalid)
	if !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}
	if metricsSub.Snapshot().TotalEvents != 0 {
		t.Fatal("expected zero events emitted on validation failure")
	}
}
