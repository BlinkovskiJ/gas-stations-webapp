package repository

import (
	"context"
	"database/sql"
	"fmt"

	"gas-stations-backend/internal/domain"
)

// MySQLEventRepository stores and queries station audit events in MySQL.
type MySQLEventRepository struct {
	db *sql.DB
}

// NewMySQLEventRepository creates an event log repository with injected *sql.DB.
func NewMySQLEventRepository(db *sql.DB) *MySQLEventRepository {
	return &MySQLEventRepository{db: db}
}

// SaveEvent inserts a domain event record into station_events.
func (r *MySQLEventRepository) SaveEvent(
	ctx context.Context,
	eventType string,
	stationID *uint64,
	stationName, summary string,
	payloadJSON []byte,
) error {
	const sqlStmt = `
		INSERT INTO station_events (event_type, station_id, station_name, summary, payload)
		VALUES (?, ?, ?, ?, ?)`

	var idArg any
	if stationID != nil {
		idArg = *stationID
	}
	if _, err := r.db.ExecContext(ctx, sqlStmt, eventType, idArg, stationName, summary, string(payloadJSON)); err != nil {
		return fmt.Errorf("insert station event: %w", err)
	}
	return nil
}

// ListRecent returns the latest audit events ordered newest first.
func (r *MySQLEventRepository) ListRecent(ctx context.Context, limit int) ([]domain.StationEventRecord, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	const query = `
		SELECT id, event_type, station_id, station_name, summary, occurred_at
		FROM station_events
		ORDER BY id DESC
		LIMIT ?`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("query recent events: %w", err)
	}
	defer rows.Close()

	eventsList := make([]domain.StationEventRecord, 0)
	for rows.Next() {
		var rec domain.StationEventRecord
		var nullableID sql.NullInt64
		if err := rows.Scan(&rec.ID, &rec.EventType, &nullableID, &rec.StationName, &rec.Summary, &rec.OccurredAt); err != nil {
			return nil, fmt.Errorf("scan event row: %w", err)
		}
		if nullableID.Valid && nullableID.Int64 > 0 {
			uid := uint64(nullableID.Int64)
			rec.StationID = &uid
		}
		eventsList = append(eventsList, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate event rows: %w", err)
	}
	return eventsList, nil
}
