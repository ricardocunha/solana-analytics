package processor

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"solana-poc1/internal/cache"
	"solana-poc1/internal/domain"
	"solana-poc1/internal/observability"
	"solana-poc1/internal/store"
	"solana-poc1/internal/stream"
)

func TestProcessor_IdempotencyAndRevert(t *testing.T) {
	st := store.NewInMemoryStore()
	cacheStore := cache.NewMemoryCache()
	metrics := observability.NewMetrics()
	proc := NewProcessor(stream.NewInMemoryBus(), st, cacheStore, metrics, NewSimpleAlertEngine())

	eventTime := time.Now().Add(-5 * time.Minute).UTC()
	event := domain.TransactionEvent{
		Signature: "sig-test-1",
		Slot:      100,
		BlockTime: eventTime,
		EventType: domain.EventApplied,
		TokenTransfers: []domain.TokenTransfer{
			{Mint: "USDC", Source: "WALLET_A", Destination: "WALLET_B", Amount: 1000},
		},
	}
	payload, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	msg := stream.Message{Value: payload}
	if err := proc.handleMessage(context.Background(), msg); err != nil {
		t.Fatalf("handle message: %v", err)
	}
	if err := proc.handleMessage(context.Background(), msg); err != nil {
		t.Fatalf("handle message duplicate: %v", err)
	}

	revert := event
	revert.EventType = domain.EventReverted
	payload, err = json.Marshal(revert)
	if err != nil {
		t.Fatalf("marshal revert: %v", err)
	}
	if err := proc.handleMessage(context.Background(), stream.Message{Value: payload}); err != nil {
		t.Fatalf("handle revert: %v", err)
	}

	flowA, err := st.GetWalletFlow(context.Background(), "WALLET_A", time.Hour)
	if err != nil {
		t.Fatalf("flow A: %v", err)
	}
	if flowA.Outflow != 0 {
		t.Fatalf("expected outflow 0 after revert, got %d", flowA.Outflow)
	}
	flowB, err := st.GetWalletFlow(context.Background(), "WALLET_B", time.Hour)
	if err != nil {
		t.Fatalf("flow B: %v", err)
	}
	if flowB.Inflow != 0 {
		t.Fatalf("expected inflow 0 after revert, got %d", flowB.Inflow)
	}

	metricsSnapshot := metrics.Snapshot()
	if metricsSnapshot.Skipped != 1 {
		t.Fatalf("expected 1 skipped, got %d", metricsSnapshot.Skipped)
	}
}
