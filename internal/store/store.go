package store

import (
	"context"
	"time"

	"solana-poc1/internal/domain"
)

type Store interface {
	MarkProcessed(signature string, eventType domain.EventType) bool
	ApplyEvent(ctx context.Context, event domain.TransactionEvent) error
	GetWalletFlow(ctx context.Context, wallet string, window time.Duration) (domain.WalletFlowSummary, error)
	GetTokenMetrics(ctx context.Context, mint string, window time.Duration) (domain.TokenMetrics, error)
	AddAlert(ctx context.Context, alert domain.Alert) error
	ListAlerts(ctx context.Context, limit int) ([]domain.Alert, error)
}
