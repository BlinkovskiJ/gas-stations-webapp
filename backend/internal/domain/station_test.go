package domain

import (
	"errors"
	"testing"
)

func validInput() StationInput {
	return StationInput{
		Name:         "АГЗС «Восток»",
		FuelType:     "Пропан-бутан (СУГ)",
		Latitude:     48.4802,
		Longitude:    135.0719,
		Address:      "г. Хабаровск, ул. Ленина, 15",
		WorkingHours: "Круглосуточно",
		Phone:        "+7 (4212) 45-12-90",
		Price:        29.456,
	}
}

func TestStationInputValidate_SuccessAndNormalization(t *testing.T) {
	in := validInput()
	in.Name = "  АГЗС «Восток»  "
	in.FuelType = ""

	if err := in.Validate(); err != nil {
		t.Fatalf("expected valid input, got error: %v", err)
	}
	if in.Name != "АГЗС «Восток»" {
		t.Fatalf("expected trimmed name, got %q", in.Name)
	}
	if in.FuelType != "Пропан-бутан (СУГ)" {
		t.Fatalf("expected default fuel type, got %q", in.FuelType)
	}
	if in.Price != 29.46 {
		t.Fatalf("expected rounded price 29.46, got %v", in.Price)
	}
}

func TestStationInputValidate_InvalidFields(t *testing.T) {
	in := StationInput{
		Name:         "A",
		Latitude:     120.5,
		Longitude:    -200.0,
		Address:      "12",
		WorkingHours: "",
		Phone:        "abc",
		Price:        -5,
	}

	err := in.Validate()
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected ErrValidation, got %v", err)
	}

	var vErr *ValidationError
	if !errors.As(err, &vErr) {
		t.Fatalf("expected ValidationError type, got %T", err)
	}

	requiredKeys := []string{"name", "latitude", "longitude", "address", "working_hours", "phone", "price"}
	for _, k := range requiredKeys {
		if _, ok := vErr.Fields[k]; !ok {
			t.Errorf("expected validation error for field %q", k)
		}
	}
}
