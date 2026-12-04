package http

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"gas-stations-backend/internal/domain"
	"gas-stations-backend/internal/events"
	"gas-stations-backend/internal/service"
)

type stubStationService struct {
	stations []domain.GasStation
	err      error
}

func (s *stubStationService) CheckHealth(_ context.Context) error { return s.err }

func (s *stubStationService) ListStations(_ context.Context, _ domain.StationFilter) ([]domain.GasStation, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.stations, nil
}

func (s *stubStationService) GetStation(_ context.Context, id uint64) (domain.GasStation, error) {
	for _, st := range s.stations {
		if st.ID == id {
			return st, nil
		}
	}
	return domain.GasStation{}, domain.ErrNotFound
}

func (s *stubStationService) CreateStation(_ context.Context, in domain.StationInput) (domain.GasStation, error) {
	if err := in.Validate(); err != nil {
		return domain.GasStation{}, err
	}
	return domain.GasStation{
		ID:           99,
		Name:         in.Name,
		FuelType:     in.FuelType,
		Latitude:     in.Latitude,
		Longitude:    in.Longitude,
		Address:      in.Address,
		WorkingHours: in.WorkingHours,
		Phone:        in.Phone,
		Price:        in.Price,
	}, nil
}

func (s *stubStationService) UpdateStation(_ context.Context, id uint64, in domain.StationInput) (domain.GasStation, error) {
	if id != 1 {
		return domain.GasStation{}, domain.ErrNotFound
	}
	return domain.GasStation{ID: id, Name: in.Name, Price: in.Price}, nil
}

func (s *stubStationService) DeleteStation(_ context.Context, id uint64) error {
	if id != 1 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *stubStationService) GetActivity(_ context.Context, _ int) (service.ActivityOverview, error) {
	return service.ActivityOverview{
		Events:  []domain.StationEventRecord{},
		Metrics: events.MetricsSnapshot{TotalEvents: 2, CreatedCount: 2},
	}, nil
}

func TestRouter_StationsEndpoints(t *testing.T) {
	svc := &stubStationService{
		stations: []domain.GasStation{
			{ID: 1, Name: "АГЗС-1", Price: 29.5},
		},
	}
	router := NewRouter(NewStationHandler(svc), "*", log.New(io.Discard, "", 0))

	// 1. GET /api/stations
	req := httptest.NewRequest(http.MethodGet, "/api/stations", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	// 2. POST /api/stations validation error (422)
	invalidBody := bytes.NewBufferString(`{"name":"A","latitude":48.4,"longitude":135.0,"address":"x","working_hours":"","phone":"","price":-1}`)
	req2 := httptest.NewRequest(http.MethodPost, "/api/stations", invalidBody)
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d body=%s", rec2.Code, rec2.Body.String())
	}

	// 3. POST /api/stations valid payload (201)
	validBody, _ := json.Marshal(domain.StationInput{
		Name:         "АГЗС Новая",
		FuelType:     "Пропан-бутан (СУГ)",
		Latitude:     48.48,
		Longitude:    135.07,
		Address:      "г. Хабаровск, ул. Ленина, 1",
		WorkingHours: "08:00 – 22:00",
		Phone:        "+7 (4212) 40-10-20",
		Price:        29.10,
	})
	req3 := httptest.NewRequest(http.MethodPost, "/api/stations", bytes.NewReader(validBody))
	rec3 := httptest.NewRecorder()
	router.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", rec3.Code, rec3.Body.String())
	}

	// 4. DELETE /api/stations/1 (204)
	req4 := httptest.NewRequest(http.MethodDelete, "/api/stations/1", nil)
	rec4 := httptest.NewRecorder()
	router.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec4.Code)
	}

	// 5. GET /api/stations/777 not found (404)
	req5 := httptest.NewRequest(http.MethodGet, "/api/stations/777", nil)
	rec5 := httptest.NewRecorder()
	router.ServeHTTP(rec5, req5)
	if rec5.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", rec5.Code)
	}
}

func TestCORSMiddleware_Preflight(t *testing.T) {
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})
	h := CORSMiddleware("http://localhost:8080", next)

	req := httptest.NewRequest(http.MethodOptions, "/api/stations", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 for OPTIONS, got %d", rec.Code)
	}
	if called {
		t.Fatal("next handler must not execute on OPTIONS preflight")
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:8080" {
		t.Fatalf("unexpected CORS header: %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
}
