package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"gas-stations-backend/internal/domain"
)

type apiErrorBody struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string, fields map[string]string) {
	writeJSON(w, status, apiErrorBody{
		Error:  message,
		Fields: fields,
	})
}

func writeDomainError(w http.ResponseWriter, err error) {
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusNotFound, "Станция не найдена", nil)
		return
	}
	var vErr *domain.ValidationError
	if errors.As(err, &vErr) {
		writeError(w, http.StatusUnprocessableEntity, "Ошибка валидации входных данных", vErr.Fields)
		return
	}
	writeError(w, http.StatusInternalServerError, "Внутренняя ошибка сервера", nil)
}
