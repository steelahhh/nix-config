package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"soularr-go/internal/api"
	"soularr-go/internal/config"
	"soularr-go/internal/queue"
	"soularr-go/internal/state"
	"soularr-go/internal/web"
)

func main() {
	configPath := flag.String("config", "/etc/soularr-go/config.toml", "path to the non-secret configuration")
	flag.Parse()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	cfg, err := config.Load(*configPath)
	if err != nil {
		logger.Error("could not load configuration", "error", err)
		os.Exit(1)
	}
	store, err := state.Open(cfg.StatePath, logger)
	if err != nil {
		logger.Error("could not open state", "error", err)
		os.Exit(1)
	}
	httpClient := &http.Client{Timeout: 30 * time.Second}
	lidarr := api.NewLidarrClient(cfg.LidarrURL, cfg.LidarrAPIKey, httpClient)
	slskd := api.NewSlskdClient(cfg.SlskdURL, cfg.SlskdAPIKey, httpClient)
	runner := queue.NewRunner(cfg, lidarr, slskd, store, logger)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go runner.Run(ctx)
	server := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           web.New(store, runner),
		ReadHeaderTimeout: 10 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serveErr <- err
		}
		stop()
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
	select {
	case err := <-serveErr:
		logger.Error("HTTP server failed", "error", err)
		os.Exit(1)
	default:
	}
}
