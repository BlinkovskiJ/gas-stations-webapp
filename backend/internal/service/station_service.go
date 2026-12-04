package service

import (
	"context"
	"fmt"
	"time"

	"gas-stations-backend/internal/domain"
	"gas-stations-backend/internal/events"
	"gas-stations-backend/internal/repository"
)

// MetricsReader exposes event counters without coupling handlers to subscriber internals (ISP).
type MetricsReader interface {
	Snapshot() events.MetricsSnapshot
}

// StationService defines business operations for managing gas stations and reading audit logs.
type StationService interface {
	ListStations(ctx context.Context, filter domain.StationFilter) ([]domain.GasStation, error)
	GetStation(ctx context.Context, id uint64) (domain.GasStation, error)
	CreateStation(ctx context.Context, input domain.StationInput) (domain.GasStation, error)
	UpdateStation(ctx context.Context, id uint64, input domain.StationInput) (domain.GasStation, error)
	DeleteStation(ctx context.Context, id uint64) error
	GetActivity(ctx context.Context, limit int) (ActivityOverview, error)
	CheckHealth(ctx context.Context) error
}

// ActivityOverview combines persisted audit records and live runtime metrics.
type ActivityOverview struct {
	Events  []domain.StationEventRecord `json:"events"`
	Metrics events.MetricsSnapshot      `json:"metrics"`
}

type stationService struct {
	repo      repository.StationRepository
	eventRepo repository.EventLogRepository
	publisher events.Publisher
	metrics   MetricsReader
}

// NewStationService constructs StationService via explicit Dependency Injection.
func NewStationService(
	repo repository.StationRepository,
	eventRepo repository.EventLogRepository,
	publisher events.Publisher,
	metrics MetricsReader,
) StationService {
	return &stationService{
		repo:      repo,
		eventRepo: eventRepo,
		publisher: publisher,
		metrics:   metrics,
	}
}

func (s *stationService) CheckHealth(ctx context.Context) error {
	return s.repo.Ping(ctx)
}

func (s *stationService) ListStations(ctx context.Context, filter domain.StationFilter) ([]domain.GasStation, error) {
	return s.repo.List(ctx, filter)
}

func (s *stationService) GetStation(ctx context.Context, id uint64) (domain.GasStation, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *stationService) CreateStation(ctx context.Context, input domain.StationInput) (domain.GasStation, error) {
	if err := input.Validate(); err != nil {
		return domain.GasStation{}, err
	}
	created, err := s.repo.Create(ctx, input)
	if err != nil {
		return domain.GasStation{}, err
	}

	s.emitEvent(ctx, events.EventStationCreated, created.ID, created.Name,
		fmt.Sprintf("Добавлена станция «%s» (%.2f руб.)", created.Name, created.Price),
		map[string]any{
			"address":   created.Address,
			"price":     created.Price,
			"fuel_type": created.FuelType,
			"latitude":  created.Latitude,
			"longitude": created.Longitude,
		},
	)
	return created, nil
}

func (s *stationService) UpdateStation(ctx context.Context, id uint64, input domain.StationInput) (domain.GasStation, error) {
	if err := input.Validate(); err != nil {
		return domain.GasStation{}, err
	}
	updated, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return domain.GasStation{}, err
	}

	s.emitEvent(ctx, events.EventStationUpdated, updated.ID, updated.Name,
		fmt.Sprintf("Обновлены параметры станции «%s» (%.2f руб.)", updated.Name, updated.Price),
		map[string]any{
			"address":       updated.Address,
			"price":         updated.Price,
			"working_hours": updated.WorkingHours,
			"phone":         updated.Phone,
		},
	)
	return updated, nil
}

func (s *stationService) DeleteStation(ctx context.Context, id uint64) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}

	s.emitEvent(ctx, events.EventStationDeleted, existing.ID, existing.Name,
		fmt.Sprintf("Удалена станция «%s» (%s)", existing.Name, existing.Address),
		map[string]any{"address": existing.Address},
	)
	return nil
}

func (s *stationService) GetActivity(ctx context.Context, limit int) (ActivityOverview, error) {
	records, err := s.eventRepo.ListRecent(ctx, limit)
	if err != nil {
		return ActivityOverview{}, err
	}
	var snap events.MetricsSnapshot
	if s.metrics != nil {
		snap = s.metrics.Snapshot()
	}
	return ActivityOverview{
		Events:  records,
		Metrics: snap,
	}, nil
}

func (s *stationService) emitEvent(
	ctx context.Context,
	evType events.EventType,
	stationID uint64,
	stationName string,
	summary string,
	payload map[string]any,
) {
	if s.publisher == nil {
		return
	}
	s.publisher.Publish(ctx, events.Event{
		Type:        evType,
		StationID:   stationID,
		StationName: stationName,
		Summary:     summary,
		Payload:     payload,
		OccurredAt:  time.Now().UTC(),
	})
}
