package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gas-stations-backend/internal/app"
	"gas-stations-backend/internal/config"
)

func main() {
	logger := log.New(os.Stdout, "[gas-api] ", log.LstdFlags|log.Lmsgprefix)

	cfg, err := config.LoadFromEnv()
	if err != nil {
		logger.Fatalf("configuration error: %v", err)
	}

	container, err := app.BuildContainer(cfg, logger)
	if err != nil {
		logger.Fatalf("bootstrap failed: %v", err)
	}

	stopCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Printf("HTTP API listening on :%s", cfg.ServerPort)
		if err := container.HTTPServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatalf("server error: %v", err)
		}
	}()

	<-stopCtx.Done()
	logger.Println("shutting down gracefully...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	container.Close(shutdownCtx)
}
