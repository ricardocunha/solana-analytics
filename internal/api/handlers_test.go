package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"solana-poc1/internal/cache"
	"solana-poc1/internal/domain"
	"solana-poc1/internal/observability"
	"solana-poc1/internal/store"
)

type walletResponse struct {
	Inflow  uint64 `json:"inflow"`
	Outflow uint64 `json:"outflow"`
}

type tokenResponse struct {
	Volume uint64 `json:"volume"`
}

func TestWalletFlowEndpoint(t *testing.T) {
	st := store.NewInMemoryStore()
	event := domain.TransactionEvent{
		Signature:      "sig-api-1",
		Slot:           10,
		BlockTime:      time.Now().Add(-2 * time.Minute).UTC(),
		EventType:      domain.EventApplied,
		TokenTransfers: []domain.TokenTransfer{{Mint: "USDC", Source: "WALLET_X", Destination: "WALLET_Y", Amount: 500}},
	}
	if err := st.ApplyEvent(context.Background(), event); err != nil {
		t.Fatalf("apply event: %v", err)
	}
	server := NewServer(st, cache.NewMemoryCache(), observability.NewMetrics())
	ts := httptest.NewServer(server.Routes())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/wallets/WALLET_X/flows?window=1h")
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var payload walletResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload.Outflow != 500 {
		t.Fatalf("expected outflow 500, got %d", payload.Outflow)
	}
}

func TestTokenMetricsEndpoint(t *testing.T) {
	st := store.NewInMemoryStore()
	event := domain.TransactionEvent{
		Signature:      "sig-api-2",
		Slot:           11,
		BlockTime:      time.Now().Add(-2 * time.Minute).UTC(),
		EventType:      domain.EventApplied,
		TokenTransfers: []domain.TokenTransfer{{Mint: "USDC", Source: "WALLET_X", Destination: "WALLET_Y", Amount: 800}},
	}
	if err := st.ApplyEvent(context.Background(), event); err != nil {
		t.Fatalf("apply event: %v", err)
	}
	server := NewServer(st, cache.NewMemoryCache(), observability.NewMetrics())
	ts := httptest.NewServer(server.Routes())
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/tokens/USDC/metrics?window=1h")
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var payload tokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload.Volume != 800 {
		t.Fatalf("expected volume 800, got %d", payload.Volume)
	}
}
