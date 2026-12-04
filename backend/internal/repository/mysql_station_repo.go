package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"gas-stations-backend/internal/domain"
)

const stationSelectColumns = `
	id, name, fuel_type, latitude, longitude, address,
	working_hours, phone, price, created_at, updated_at`

// MySQLStationRepository implements StationRepository backed by MySQL.
type MySQLStationRepository struct {
	db *sql.DB
}

// NewMySQLStationRepository creates a repository using an injected *sql.DB handle.
func NewMySQLStationRepository(db *sql.DB) *MySQLStationRepository {
	return &MySQLStationRepository{db: db}
}

// Ping verifies database connectivity.
func (r *MySQLStationRepository) Ping(ctx context.Context) error {
	return r.db.PingContext(ctx)
}

// List returns gas stations matching optional text, fuel-type, and max-price filters.
func (r *MySQLStationRepository) List(ctx context.Context, filter domain.StationFilter) ([]domain.GasStation, error) {
	where, args := buildStationFilterClause(filter)
	query := fmt.Sprintf("SELECT %s FROM gas_stations %s ORDER BY id ASC", stationSelectColumns, where)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query stations: %w", err)
	}
	defer rows.Close()

	stations := make([]domain.GasStation, 0)
	for rows.Next() {
		station, scanErr := scanStation(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan station row: %w", scanErr)
		}
		stations = append(stations, station)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate station rows: %w", err)
	}
	return stations, nil
}

// GetByID retrieves a single station or returns domain.ErrNotFound.
func (r *MySQLStationRepository) GetByID(ctx context.Context, id uint64) (domain.GasStation, error) {
	query := fmt.Sprintf("SELECT %s FROM gas_stations WHERE id = ?", stationSelectColumns)
	station, err := scanStation(r.db.QueryRowContext(ctx, query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.GasStation{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.GasStation{}, fmt.Errorf("get station by id: %w", err)
	}
	return station, nil
}

// Create inserts a new gas station record and returns the stored row.
func (r *MySQLStationRepository) Create(ctx context.Context, input domain.StationInput) (domain.GasStation, error) {
	const insertSQL = `
		INSERT INTO gas_stations (
			name, fuel_type, latitude, longitude, address, working_hours, phone, price
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	res, err := r.db.ExecContext(
		ctx,
		insertSQL,
		input.Name,
		input.FuelType,
		input.Latitude,
		input.Longitude,
		input.Address,
		input.WorkingHours,
		input.Phone,
		input.Price,
	)
	if err != nil {
		return domain.GasStation{}, fmt.Errorf("insert station: %w", err)
	}

	lastID, err := res.LastInsertId()
	if err != nil {
		return domain.GasStation{}, fmt.Errorf("read inserted id: %w", err)
	}
	return r.GetByID(ctx, uint64(lastID))
}

// Update modifies an existing gas station by ID and returns the updated entity.
func (r *MySQLStationRepository) Update(ctx context.Context, id uint64, input domain.StationInput) (domain.GasStation, error) {
	const updateSQL = `
		UPDATE gas_stations
		SET name = ?, fuel_type = ?, latitude = ?, longitude = ?,
		    address = ?, working_hours = ?, phone = ?, price = ?
		WHERE id = ?`

	res, err := r.db.ExecContext(
		ctx,
		updateSQL,
		input.Name,
		input.FuelType,
		input.Latitude,
		input.Longitude,
		input.Address,
		input.WorkingHours,
		input.Phone,
		input.Price,
		id,
	)
	if err != nil {
		return domain.GasStation{}, fmt.Errorf("update station: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return domain.GasStation{}, fmt.Errorf("check updated rows: %w", err)
	}
	if affected == 0 {
		// Verify existence because MySQL reports 0 affected rows when values are unchanged.
		return r.GetByID(ctx, id)
	}
	return r.GetByID(ctx, id)
}

// Delete removes a gas station by ID or returns domain.ErrNotFound.
func (r *MySQLStationRepository) Delete(ctx context.Context, id uint64) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM gas_stations WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete station: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted rows: %w", err)
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanStation(scanner rowScanner) (domain.GasStation, error) {
	var s domain.GasStation
	err := scanner.Scan(
		&s.ID,
		&s.Name,
		&s.FuelType,
		&s.Latitude,
		&s.Longitude,
		&s.Address,
		&s.WorkingHours,
		&s.Phone,
		&s.Price,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	return s, err
}

func buildStationFilterClause(filter domain.StationFilter) (string, []any) {
	clauses := make([]string, 0, 3)
	args := make([]any, 0, 4)

	if q := strings.TrimSpace(filter.Query); q != "" {
		pattern := "%" + q + "%"
		clauses = append(clauses, "(name LIKE ? OR address LIKE ?)")
		args = append(args, pattern, pattern)
	}
	if ft := strings.TrimSpace(filter.FuelType); ft != "" {
		clauses = append(clauses, "fuel_type = ?")
		args = append(args, ft)
	}
	if filter.MaxPrice != nil && *filter.MaxPrice > 0 {
		clauses = append(clauses, "price <= ?")
		args = append(args, *filter.MaxPrice)
	}

	if len(clauses) == 0 {
		return "", args
	}
	return "WHERE " + strings.Join(clauses, " AND "), args
}
