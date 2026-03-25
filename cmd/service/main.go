package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/app"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/config"
	_ "github.com/avito-internships/test-backend-1-SitnikovArtem06/docs/swagger"
	"github.com/avito-internships/test-backend-1-SitnikovArtem06/internal/platform/logx"
)

// @title Room Booking Service
// @version 1.0
// @description Service for booking meeting rooms.
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	cfg := config.Load()
	logger := logx.New(cfg.LogLevel, cfg.LogFormat)
	slog.SetDefault(logger)

	application, err := app.New(cfg)
	if err != nil {
		logger.Error("failed to initialize application", "error", err)

		os.Exit(1)
	}
	defer func() {
		if err := application.Close(); err != nil {
			logger.Error("failed to close application", "error", err)
		}
	}()

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           application.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Info("starting service", "http_addr", cfg.HTTPAddr)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()

		logger.Info("shutting down service")

		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("failed to shutdown http server", "error", err)
		}
	}()

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("http server stopped with error", "error", err)
		os.Exit(1)
	}
}
