package main

import (
	"context"
	"log"
	"os"

	"solana-poc1/internal/ingest"
	"solana-poc1/internal/observability"
	"solana-poc1/internal/stream"
)

func main() {
	dataFile := envOrDefault("DATA_FILE", "./data/sample_transactions.json")
	bus := stream.NewInMemoryBus()
	metrics := observability.NewMetrics()
	loader := ingest.NewLoader(bus, metrics)

	if err := loader.LoadFile(context.Background(), dataFile); err != nil {
		log.Fatal(err)
	}
	log.Println("ingest complete")
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
