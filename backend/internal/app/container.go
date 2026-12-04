package app

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"gas-stations-backend/internal/config"
	"gas-stations-backend/internal/events"
	"gas-stations-backend/internal/repository"
	"gas-stations-backend/internal/service"
	httptransport "gas-stations-backend/internal/transport/http"
)

// Container acts as the Dependency Injection composition root for backend services.
type Container struct {
	Config     config.Config
	DB         *sql.DB
	EventBus   *events.InMemoryBus
	HTTPServer *http.Server
	Logger     *log.Logger
}

// BuildContainer wires database, repositories, event subscribers, services, and HTTP server.
func BuildContainer(cfg config.Config, logger *log.Logger) (*Container, error) {
	db, err := connectWithRetry(cfg.DSN(), logger, 20, 2*time.Second)
	if err != nil {
		return nil, err
	}

	stationRepo := repository.NewMySQLStationRepository(db)
	eventRepo := repository.NewMySQLEventRepository(db)

	bus := events.NewInMemoryBus(logger)
	auditSub := events.NewAuditLogSubscriber(eventRepo)
	metricsSub := events.NewMetricsSubscriber()
	auditSub.Register(bus)
	metricsSub.Register(bus)

	stationSvc := service.NewStationService(stationRepo, eventRepo, bus, metricsSub)
	handler := httptransport.NewStationHandler(stationSvc)
	router := httptransport.NewRouter(handler, cfg.AllowedOrigin, logger)

	srv := &http.Server{
		Addr:              ":" + cfg.ServerPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	return &Container{
		Config:     cfg,
		DB:         db,
		EventBus:   bus,
		HTTPServer: srv,
		Logger:     logger,
	}, nil
}

// Close releases infrastructure resources cleanly during shutdown.
func (c *Container) Close(ctx context.Context) {
	if c.HTTPServer != nil {
		_ = c.HTTPServer.Shutdown(ctx)
	}
	if c.DB != nil {
		_ = c.DB.Close()
	}
}

func connectWithRetry(dsn string, logger *log.Logger, attempts int, delay time.Duration) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open mysql handle: %w", err)
	}
	db.SetMaxOpenConns(15)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	for i := 1; i <= attempts; i++ {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		pingErr := db.PingContext(ctx)
		cancel()
		if pingErr == nil {
			return db, nil
		}
		if logger != nil {
			logger.Printf("waiting for MySQL (%d/%d): %v", i, attempts, pingErr)
		}
		time.Sleep(delay)
	}
	_ = db.Close()
	return nil, fmt.Errorf("failed to connect to MySQL after %d attempts", attempts)
}
