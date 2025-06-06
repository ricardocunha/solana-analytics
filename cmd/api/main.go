package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"solana-poc1/internal/api"
	"solana-poc1/internal/cache"
	"solana-poc1/internal/observability"
	"solana-poc1/internal/store"
)

func main() {
	addr := envOrDefault("API_ADDR", ":8080")
	metrics := observability.NewMetrics()
	st := store.NewInMemoryStore()
	cacheStore := cache.NewMemoryCache()
	server := api.NewServer(st, cacheStore, metrics)

	log.Printf("api listening on %s", addr)
	srv := &http.Server{
		Addr:              addr,
		Handler:           server.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
