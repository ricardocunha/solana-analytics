package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"solana-poc1/internal/cache"
	"solana-poc1/internal/observability"
	"solana-poc1/internal/processor"
	"solana-poc1/internal/store"
	"solana-poc1/internal/stream"
)

func main() {
	bus := stream.NewInMemoryBus()
	metrics := observability.NewMetrics()
	st := store.NewInMemoryStore()
	cacheStore := cache.NewMemoryCache()
	proc := processor.NewProcessor(bus, st, cacheStore, metrics, processor.NewSimpleAlertEngine())

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	log.Println("processor running")
	if err := proc.Run(ctx); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
	log.Println("processor stopped")
}
