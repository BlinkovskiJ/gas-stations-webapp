package http

import (
	"log"
	"net/http"
)

// NewRouter registers REST API routes and wraps them with CORS and logging middleware.
func NewRouter(handler *StationHandler, allowedOrigin string, logger *log.Logger) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", handler.Health)
	mux.HandleFunc("GET /api/stations", handler.ListStations)
	mux.HandleFunc("POST /api/stations", handler.CreateStation)
	mux.HandleFunc("GET /api/stations/{id}", handler.GetStation)
	mux.HandleFunc("PUT /api/stations/{id}", handler.UpdateStation)
	mux.HandleFunc("DELETE /api/stations/{id}", handler.DeleteStation)
	mux.HandleFunc("GET /api/events", handler.GetActivity)

	return CORSMiddleware(allowedOrigin, RequestLogger(logger, mux))
}
