package http

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"gas-stations-backend/internal/domain"
	"gas-stations-backend/internal/service"
)

// StationHandler translates HTTP requests into StationService calls (SRP).
type StationHandler struct {
	service   service.StationService
	startedAt time.Time
}

// NewStationHandler constructs a handler with injected StationService dependency.
func NewStationHandler(svc service.StationService) *StationHandler {
	return &StationHandler{
		service:   svc,
		startedAt: time.Now().UTC(),
	}
}

func (h *StationHandler) Health(w http.ResponseWriter, r *http.Request) {
	if err := h.service.CheckHealth(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "База данных недоступна", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "ok",
		"database":       "connected",
		"uptime_seconds": int(time.Since(h.startedAt).Seconds()),
	})
}

func (h *StationHandler) ListStations(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := domain.StationFilter{
		Query:    strings.TrimSpace(q.Get("q")),
		FuelType: strings.TrimSpace(q.Get("fuel_type")),
	}
	if maxPriceRaw := strings.TrimSpace(q.Get("max_price")); maxPriceRaw != "" {
		val, err := strconv.ParseFloat(maxPriceRaw, 64)
		if err != nil || val <= 0 {
			writeError(w, http.StatusBadRequest, "Некорректное значение параметра max_price", nil)
			return
		}
		filter.MaxPrice = &val
	}

	stations, err := h.service.ListStations(r.Context(), filter)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": stations,
		"total": len(stations),
	})
}

func (h *StationHandler) GetStation(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	station, err := h.service.GetStation(r.Context(), id)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, station)
}

func (h *StationHandler) CreateStation(w http.ResponseWriter, r *http.Request) {
	input, ok := decodeStationInput(w, r)
	if !ok {
		return
	}
	created, err := h.service.CreateStation(r.Context(), input)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *StationHandler) UpdateStation(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	input, ok := decodeStationInput(w, r)
	if !ok {
		return
	}
	updated, err := h.service.UpdateStation(r.Context(), id, input)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *StationHandler) DeleteStation(w http.ResponseWriter, r *http.Request) {
	id, ok := parseIDParam(w, r)
	if !ok {
		return
	}
	if err := h.service.DeleteStation(r.Context(), id); err != nil {
		writeDomainError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *StationHandler) GetActivity(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err == nil && parsed > 0 {
			limit = parsed
		}
	}
	overview, err := h.service.GetActivity(r.Context(), limit)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, overview)
}

func parseIDParam(w http.ResponseWriter, r *http.Request) (uint64, bool) {
	raw := r.PathValue("id")
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		writeError(w, http.StatusBadRequest, "Некорректный идентификатор станции", nil)
		return 0, false
	}
	return id, true
}

func decodeStationInput(w http.ResponseWriter, r *http.Request) (domain.StationInput, bool) {
	defer r.Body.Close()
	var input domain.StationInput
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "Некорректный формат JSON в теле запроса", nil)
		return domain.StationInput{}, false
	}
	return input, true
}
