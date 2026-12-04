package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"gas-stations-backend/internal/domain"
)

func stationColumns() []string {
	return []string{
		"id", "name", "fuel_type", "latitude", "longitude",
		"address", "working_hours", "phone", "price", "created_at", "updated_at",
	}
}

func TestMySQLStationRepository_ListWithFilters(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewMySQLStationRepository(db)
	now := time.Now()
	maxPrice := 30.0

	rows := sqlmock.NewRows(stationColumns()).AddRow(
		1, "АГЗС Восток", "Пропан-бутан (СУГ)", 48.48, 135.07,
		"ул. Карла Маркса, 96А", "Круглосуточно", "+7 (4212) 41-20-15", 29.50, now, now,
	)

	mock.ExpectQuery("SELECT .* FROM gas_stations WHERE \\(name LIKE \\? OR address LIKE \\?\\) AND fuel_type = \\? AND price <= \\? ORDER BY id ASC").
		WithArgs("%Восток%", "%Восток%", "Пропан-бутан (СУГ)", 30.0).
		WillReturnRows(rows)

	items, err := repo.List(context.Background(), domain.StationFilter{
		Query:    "Восток",
		FuelType: "Пропан-бутан (СУГ)",
		MaxPrice: &maxPrice,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(items) != 1 || items[0].Name != "АГЗС Восток" {
		t.Fatalf("unexpected stations returned: %+v", items)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestMySQLStationRepository_GetByIDNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewMySQLStationRepository(db)
	mock.ExpectQuery("SELECT .* FROM gas_stations WHERE id = \\?").
		WithArgs(uint64(999)).
		WillReturnError(sql.ErrNoRows)

	_, err = repo.GetByID(context.Background(), 999)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("expected domain.ErrNotFound, got %v", err)
	}
}

func TestMySQLStationRepository_CreateAndDelete(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewMySQLStationRepository(db)
	now := time.Now()
	input := domain.StationInput{
		Name:         "АГЗС Новая",
		FuelType:     "Метан (КПГ)",
		Latitude:     48.50,
		Longitude:    135.09,
		Address:      "ул. Воронежская, 10",
		WorkingHours: "08:00 – 22:00",
		Phone:        "+7 (4212) 11-22-33",
		Price:        25.40,
	}

	mock.ExpectExec("INSERT INTO gas_stations").
		WithArgs(input.Name, input.FuelType, input.Latitude, input.Longitude, input.Address, input.WorkingHours, input.Phone, input.Price).
		WillReturnResult(sqlmock.NewResult(8, 1))

	rows := sqlmock.NewRows(stationColumns()).AddRow(
		8, input.Name, input.FuelType, input.Latitude, input.Longitude,
		input.Address, input.WorkingHours, input.Phone, input.Price, now, now,
	)
	mock.ExpectQuery("SELECT .* FROM gas_stations WHERE id = \\?").
		WithArgs(uint64(8)).
		WillReturnRows(rows)

	created, err := repo.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if created.ID != 8 || created.Name != input.Name {
		t.Fatalf("unexpected created station: %+v", created)
	}

	mock.ExpectExec("DELETE FROM gas_stations WHERE id = \\?").
		WithArgs(uint64(8)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Delete(context.Background(), 8); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestMySQLStationRepository_Update(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewMySQLStationRepository(db)
	now := time.Now()
	input := domain.StationInput{
		Name:         "АГЗС Обновленная",
		FuelType:     "Пропан-бутан (СУГ)",
		Latitude:     48.49,
		Longitude:    135.08,
		Address:      "ул. Ленина, 20",
		WorkingHours: "Круглосуточно",
		Phone:        "+7 (4212) 44-55-66",
		Price:        30.25,
	}

	mock.ExpectExec("UPDATE gas_stations").
		WithArgs(input.Name, input.FuelType, input.Latitude, input.Longitude, input.Address, input.WorkingHours, input.Phone, input.Price, uint64(3)).
		WillReturnResult(sqlmock.NewResult(0, 1))

	rows := sqlmock.NewRows(stationColumns()).AddRow(
		3, input.Name, input.FuelType, input.Latitude, input.Longitude,
		input.Address, input.WorkingHours, input.Phone, input.Price, now, now,
	)
	mock.ExpectQuery("SELECT .* FROM gas_stations WHERE id = \\?").
		WithArgs(uint64(3)).
		WillReturnRows(rows)

	updated, err := repo.Update(context.Background(), 3, input)
	if err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if updated.Price != 30.25 || updated.Name != input.Name {
		t.Fatalf("unexpected updated station: %+v", updated)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}

func TestMySQLEventRepository_SaveAndListRecent(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewMySQLEventRepository(db)
	stationID := uint64(5)

	mock.ExpectExec("INSERT INTO station_events").
		WithArgs("station.created", stationID, "АГЗС Восток", "Добавлена станция", `{"price":29.5}`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.SaveEvent(context.Background(), "station.created", &stationID, "АГЗС Восток", "Добавлена станция", []byte(`{"price":29.5}`)); err != nil {
		t.Fatalf("save event failed: %v", err)
	}

	now := time.Now()
	rows := sqlmock.NewRows([]string{"id", "event_type", "station_id", "station_name", "summary", "occurred_at"}).
		AddRow(1, "station.created", 5, "АГЗС Восток", "Добавлена станция", now)
	mock.ExpectQuery("SELECT id, event_type, station_id, station_name, summary, occurred_at FROM station_events").
		WithArgs(10).
		WillReturnRows(rows)

	list, err := repo.ListRecent(context.Background(), 10)
	if err != nil {
		t.Fatalf("list recent failed: %v", err)
	}
	if len(list) != 1 || list[0].StationID == nil || *list[0].StationID != 5 {
		t.Fatalf("unexpected events list: %+v", list)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectations: %v", err)
	}
}
