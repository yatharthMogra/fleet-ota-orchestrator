package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tesla-1/internal/api"
	"tesla-1/internal/campaign"
	"tesla-1/internal/config"
	"tesla-1/internal/kafka"
	"tesla-1/internal/observability"
	"tesla-1/internal/safety"
	"tesla-1/internal/store"
)

func main() {
	cfg := config.Load()
	metrics := observability.NewMetrics()
	repo := store.NewInMemoryRepository()
	safetyController := safety.NewController(cfg.Safety)
	engine := campaign.NewService(repo, safetyController, metrics)
	publisher := kafka.NewMemoryPublisher()
	consumer := kafka.NewStatusConsumer(repo, engine, metrics)

	server := api.NewServer(api.Dependencies{
		Config:    cfg,
		Service:   engine,
		Publisher: publisher,
		Consumer:  consumer,
		Metrics:   metrics,
	})

	httpServer := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      server.Routes(),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("orchestrator listening on %s", cfg.HTTPAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}
