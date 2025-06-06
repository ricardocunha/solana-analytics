package processor

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"solana-poc1/internal/cache"
	"solana-poc1/internal/domain"
	"solana-poc1/internal/observability"
	"solana-poc1/internal/store"
	"solana-poc1/internal/stream"
)

type Processor struct {
	Store       store.Store
	Cache       cache.Cache
	Metrics     *observability.Metrics
	Alerts      AlertEngine
	CacheTTL    time.Duration
	Topic       string
	Bus         stream.Bus
	WorkerCount int
}

func NewProcessor(bus stream.Bus, store store.Store, cache cache.Cache, metrics *observability.Metrics, alerts AlertEngine) *Processor {
	return &Processor{
		Store:       store,
		Cache:       cache,
		Metrics:     metrics,
		Alerts:      alerts,
		CacheTTL:    30 * time.Second,
		Topic:       stream.TopicTransactions,
		Bus:         bus,
		WorkerCount: 1,
	}
}

func (p *Processor) Run(ctx context.Context) error {
	if p.Bus == nil {
		return errors.New("bus is nil")
	}
	if p.Store == nil {
		return errors.New("store is nil")
	}
	if p.Metrics == nil {
		p.Metrics = observability.NewMetrics()
	}
	if p.Alerts == nil {
		p.Alerts = NewSimpleAlertEngine()
	}
	if p.CacheTTL == 0 {
		p.CacheTTL = 30 * time.Second
	}
	msgs, err := p.Bus.Subscribe(ctx, p.Topic)
	if err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case msg, ok := <-msgs:
			if !ok {
				return nil
			}
			if err := p.handleMessage(ctx, msg); err != nil {
				// Keep the pipeline running; metrics still track lag.
				continue
			}
		}
	}
}

func (p *Processor) handleMessage(ctx context.Context, msg stream.Message) error {
	var event domain.TransactionEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		return err
	}
	if !p.Store.MarkProcessed(event.Signature, event.EventType) {
		p.Metrics.RecordSkipped()
		return nil
	}
	if err := p.Store.ApplyEvent(ctx, event); err != nil {
		return err
	}
	p.Metrics.RecordProcessed(event.Slot)
	for _, alert := range p.Alerts.Evaluate(event) {
		_ = p.Store.AddAlert(ctx, alert)
		p.Metrics.RecordAlert()
	}
	p.primeCache(ctx, event)
	return nil
}

func (p *Processor) primeCache(ctx context.Context, event domain.TransactionEvent) {
	if p.Cache == nil {
		return
	}
	for _, transfer := range event.TokenTransfers {
		wallets := []string{transfer.Source, transfer.Destination}
		walletKeys := []string{
			cacheKeyWallet(transfer.Source, 30*time.Minute),
			cacheKeyWallet(transfer.Destination, 30*time.Minute),
		}
		for i, key := range walletKeys {
			if key == "" {
				continue
			}
			wallet := wallets[i]
			if summary, err := p.Store.GetWalletFlow(ctx, wallet, 30*time.Minute); err == nil {
				if payload, err := json.Marshal(summary); err == nil {
					p.Cache.Set(ctx, key, payload, p.CacheTTL)
				}
			}
		}
		tokenKey := cacheKeyToken(transfer.Mint, 1*time.Hour)
		if tokenKey == "" {
			continue
		}
		if metrics, err := p.Store.GetTokenMetrics(ctx, transfer.Mint, 1*time.Hour); err == nil {
			if payload, err := json.Marshal(metrics); err == nil {
				p.Cache.Set(ctx, tokenKey, payload, p.CacheTTL)
			}
		}
	}
}

func cacheKeyWallet(wallet string, window time.Duration) string {
	if wallet == "" {
		return ""
	}
	return "wallet:" + wallet + ":" + window.String()
}

func cacheKeyToken(mint string, window time.Duration) string {
	if mint == "" {
		return ""
	}
	return "token:" + mint + ":" + window.String()
}
