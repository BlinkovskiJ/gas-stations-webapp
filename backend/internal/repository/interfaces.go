package repository

import (
	"context"

	"gas-stations-backend/internal/domain"
)

// StationRepository abstracts persistence operations for gas stations (DIP).
type StationRepository interface {
	List(ctx context.Context, filter domain.StationFilter) ([]domain.GasStation, error)
	GetByID(ctx context.Context, id uint64) (domain.GasStation, error)
	Create(ctx context.Context, input domain.StationInput) (domain.GasStation, error)
	Update(ctx context.Context, id uint64, input domain.StationInput) (domain.GasStation, error)
	Delete(ctx context.Context, id uint64) error
	Ping(ctx context.Context) error
}

// EventLogRepository abstracts audit event persistence and querying (ISP).
type EventLogRepository interface {
	SaveEvent(ctx context.Context, eventType string, stationID *uint64, stationName, summary string, payloadJSON []byte) error
	ListRecent(ctx context.Context, limit int) ([]domain.StationEventRecord, error)
}
