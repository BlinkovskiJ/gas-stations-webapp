package domain

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
	"time"
)

var (
	// ErrNotFound indicates the requested station does not exist.
	ErrNotFound = errors.New("station not found")
	// ErrValidation indicates domain validation rules failed.
	ErrValidation = errors.New("validation failed")
)

var phoneRegex = regexp.MustCompile(`^[+0-9()\-\s]{6,32}$`)

// ValidationError carries field-level feedback while wrapping ErrValidation.
type ValidationError struct {
	Fields map[string]string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %d field error(s)", ErrValidation.Error(), len(e.Fields))
}

func (e *ValidationError) Unwrap() error {
	return ErrValidation
}

// GasStation represents a persisted gas refueling station entity.
type GasStation struct {
	ID           uint64    `json:"id"`
	Name         string    `json:"name"`
	FuelType     string    `json:"fuel_type"`
	Latitude     float64   `json:"latitude"`
	Longitude    float64   `json:"longitude"`
	Address      string    `json:"address"`
	WorkingHours string    `json:"working_hours"`
	Phone        string    `json:"phone"`
	Price        float64   `json:"price"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// StationInput captures validated payload fields for creating or updating a station.
type StationInput struct {
	Name         string  `json:"name"`
	FuelType     string  `json:"fuel_type"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	Address      string  `json:"address"`
	WorkingHours string  `json:"working_hours"`
	Phone        string  `json:"phone"`
	Price        float64 `json:"price"`
}

// StationFilter defines optional query filters when listing gas stations.
type StationFilter struct {
	Query    string
	FuelType string
	MaxPrice *float64
}

// Normalize trims string fields and assigns defaults where applicable.
func (in *StationInput) Normalize() {
	in.Name = strings.TrimSpace(in.Name)
	in.FuelType = strings.TrimSpace(in.FuelType)
	if in.FuelType == "" {
		in.FuelType = "Пропан-бутан (СУГ)"
	}
	in.Address = strings.TrimSpace(in.Address)
	in.WorkingHours = strings.TrimSpace(in.WorkingHours)
	in.Phone = strings.TrimSpace(in.Phone)
	in.Price = math.Round(in.Price*100) / 100
}

// Validate checks domain invariants for station coordinates, contact details, and pricing.
func (in *StationInput) Validate() error {
	in.Normalize()
	errs := make(map[string]string)

	if len([]rune(in.Name)) < 2 || len([]rune(in.Name)) > 120 {
		errs["name"] = "Название станции должно содержать от 2 до 120 символов"
	}
	if len([]rune(in.FuelType)) < 2 || len([]rune(in.FuelType)) > 64 {
		errs["fuel_type"] = "Укажите тип газового топлива (от 2 до 64 символов)"
	}
	if math.IsNaN(in.Latitude) || math.IsInf(in.Latitude, 0) || in.Latitude < -90 || in.Latitude > 90 {
		errs["latitude"] = "Широта должна находиться в диапазоне от -90 до 90"
	}
	if math.IsNaN(in.Longitude) || math.IsInf(in.Longitude, 0) || in.Longitude < -180 || in.Longitude > 180 {
		errs["longitude"] = "Долгота должна находиться в диапазоне от -180 до 180"
	}
	if len([]rune(in.Address)) < 4 || len([]rune(in.Address)) > 255 {
		errs["address"] = "Адрес должен содержать от 4 до 255 символов"
	}
	if len([]rune(in.WorkingHours)) < 3 || len([]rune(in.WorkingHours)) > 120 {
		errs["working_hours"] = "Укажите время работы (от 3 до 120 символов)"
	}
	if !phoneRegex.MatchString(in.Phone) {
		errs["phone"] = "Некорректный формат номера телефона"
	}
	if math.IsNaN(in.Price) || math.IsInf(in.Price, 0) || in.Price <= 0 || in.Price > 10000 {
		errs["price"] = "Цена должна быть больше 0 и не превышать 10000"
	}

	if len(errs) > 0 {
		return &ValidationError{Fields: errs}
	}
	return nil
}

// StationEventRecord mirrors persisted domain events for API inspection.
type StationEventRecord struct {
	ID          uint64    `json:"id"`
	EventType   string    `json:"event_type"`
	StationID   *uint64   `json:"station_id,omitempty"`
	StationName string    `json:"station_name"`
	Summary     string    `json:"summary"`
	OccurredAt  time.Time `json:"occurred_at"`
}
