package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"solana-poc1/internal/api"
	"solana-poc1/internal/cache"
	"solana-poc1/internal/ingest"
	"solana-poc1/internal/observability"
	"solana-poc1/internal/processor"
	"solana-poc1/internal/store"
	"solana-poc1/internal/stream"
)

func main() {
	addr := envOrDefault("API_ADDR", ":8080")
	dataFile := envOrDefault("DATA_FILE", "./data/sample_transactions.json")
	interval := envDuration("INGEST_INTERVAL", 20*time.Second)

	bus := stream.NewInMemoryBus()
	metrics := observability.NewMetrics()
	st := store.NewInMemoryStore()
	cacheStore := cache.NewMemoryCache()

	proc := processor.NewProcessor(bus, st, cacheStore, metrics, processor.NewSimpleAlertEngine())
	loader := ingest.NewLoader(bus, metrics)
	server := api.NewServer(st, cacheStore, metrics)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		srv := &http.Server{
			Addr:              addr,
			Handler:           server.Routes(),
			ReadHeaderTimeout: 5 * time.Second,
		}
		log.Printf("api listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && ctx.Err() == nil {
			log.Printf("api error: %v", err)
		}
	}()

	go func() {
		log.Println("processor running")
		if err := proc.Run(ctx); err != nil && ctx.Err() == nil {
			log.Printf("processor error: %v", err)
		}
	}()

	log.Printf("ingest loop running every %s", interval)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := loader.LoadFile(ctx, dataFile); err != nil {
			log.Printf("ingest error: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if parsed, err := time.ParseDuration(value); err == nil {
			return parsed
		}
	}
	return fallback
}
