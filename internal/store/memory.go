package store

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"solana-poc1/internal/domain"
)

type Clock interface {
	Now() time.Time
}

type realClock struct{}

func (realClock) Now() time.Time {
	return time.Now().UTC()
}

type walletBucket struct {
	inflow         int64
	outflow        int64
	counterparties map[string]int64
}

type tokenBucket struct {
	volume         int64
	liquidityDelta int64
}

type InMemoryStore struct {
	mu            sync.RWMutex
	clock         Clock
	processed     map[string]domain.EventType
	walletBuckets map[string]map[int64]*walletBucket
	tokenBuckets  map[string]map[int64]*tokenBucket
	tokenHolders  map[string]map[string]int64
	alerts        []domain.Alert
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		clock:         realClock{},
		processed:     make(map[string]domain.EventType),
		walletBuckets: make(map[string]map[int64]*walletBucket),
		tokenBuckets:  make(map[string]map[int64]*tokenBucket),
		tokenHolders:  make(map[string]map[string]int64),
		alerts:        make([]domain.Alert, 0, 128),
	}
}

func (s *InMemoryStore) MarkProcessed(signature string, eventType domain.EventType) bool {
	if signature == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	prev, ok := s.processed[signature]
	if !ok {
		s.processed[signature] = eventType
		return true
	}
	if prev == eventType {
		return false
	}
	// Allow a reverted event to compensate an applied event.
	s.processed[signature] = eventType
	return true
}

func (s *InMemoryStore) ApplyEvent(_ context.Context, event domain.TransactionEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	sign := int64(1)
	if event.EventType == domain.EventReverted {
		sign = -1
	}

	bucketKey := timeBucket(event.BlockTime)
	for _, transfer := range event.TokenTransfers {
		if transfer.Mint == "" {
			continue
		}
		amount := int64(transfer.Amount) * sign
		s.applyWalletDelta(bucketKey, transfer.Source, transfer.Destination, 0, amount)
		s.applyWalletDelta(bucketKey, transfer.Destination, transfer.Source, amount, 0)

		s.applyTokenBucket(bucketKey, transfer, event.Programs, sign)
		s.applyHolderDelta(transfer.Mint, transfer.Source, -int64(transfer.Amount)*sign)
		s.applyHolderDelta(transfer.Mint, transfer.Destination, int64(transfer.Amount)*sign)
	}
	return nil
}

func (s *InMemoryStore) GetWalletFlow(_ context.Context, wallet string, window time.Duration) (domain.WalletFlowSummary, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	buckets := s.walletBuckets[wallet]
	summary := domain.WalletFlowSummary{
		Wallet:      wallet,
		Window:      window,
		LastUpdated: s.clock.Now(),
	}
	if len(buckets) == 0 {
		return summary, nil
	}
	cutoff := s.clock.Now().Add(-window)
	counterparties := make(map[string]int64)
	var inflow int64
	var outflow int64
	for ts, bucket := range buckets {
		bucketTime := time.Unix(ts, 0).UTC()
		if bucketTime.Before(cutoff) {
			continue
		}
		inflow += bucket.inflow
		outflow += bucket.outflow
		for counterparty, amount := range bucket.counterparties {
			counterparties[counterparty] += amount
		}
	}
	if inflow < 0 {
		inflow = 0
	}
	if outflow < 0 {
		outflow = 0
	}
	entries := make([]domain.Counterparty, 0, len(counterparties))
	for counterparty, amount := range counterparties {
		if amount <= 0 {
			continue
		}
		entries = append(entries, domain.Counterparty{Address: counterparty, Amount: uint64(amount)})
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Amount > entries[j].Amount
	})
	if len(entries) > 5 {
		entries = entries[:5]
	}
	summary.Inflow = uint64(inflow)
	summary.Outflow = uint64(outflow)
	summary.NetFlow = int64(summary.Inflow) - int64(summary.Outflow)
	summary.TopCounterparties = entries
	return summary, nil
}

func (s *InMemoryStore) GetTokenMetrics(_ context.Context, mint string, window time.Duration) (domain.TokenMetrics, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	buckets := s.tokenBuckets[mint]
	metrics := domain.TokenMetrics{
		Mint:        mint,
		Window:      window,
		LastUpdated: s.clock.Now(),
	}
	if len(buckets) == 0 {
		return metrics, nil
	}
	cutoff := s.clock.Now().Add(-window)
	var volume int64
	var liquidity int64
	for ts, bucket := range buckets {
		bucketTime := time.Unix(ts, 0).UTC()
		if bucketTime.Before(cutoff) {
			continue
		}
		volume += bucket.volume
		liquidity += bucket.liquidityDelta
	}
	if volume < 0 {
		volume = 0
	}

	holders := s.tokenHolders[mint]
	var total int64
	var top int64
	var count int
	for _, balance := range holders {
		if balance <= 0 {
			continue
		}
		count++
		total += balance
		if balance > top {
			top = balance
		}
	}
	concentration := 0.0
	if total > 0 {
		concentration = float64(top) / float64(total)
	}
	metrics.Volume = uint64(volume)
	metrics.LiquidityDelta = liquidity
	metrics.HolderCount = count
	metrics.TopHolderConcentration = concentration
	return metrics, nil
}

func (s *InMemoryStore) AddAlert(_ context.Context, alert domain.Alert) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if alert.CreatedAt.IsZero() {
		alert.CreatedAt = s.clock.Now()
	}
	s.alerts = append(s.alerts, alert)
	if len(s.alerts) > 1000 {
		s.alerts = s.alerts[len(s.alerts)-1000:]
	}
	return nil
}

func (s *InMemoryStore) ListAlerts(_ context.Context, limit int) ([]domain.Alert, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 {
		limit = 10
	}
	if limit > len(s.alerts) {
		limit = len(s.alerts)
	}
	start := len(s.alerts) - limit
	result := make([]domain.Alert, 0, limit)
	for i := len(s.alerts) - 1; i >= start; i-- {
		result = append(result, s.alerts[i])
	}
	return result, nil
}

func (s *InMemoryStore) applyWalletDelta(bucketKey int64, wallet, counterparty string, inflowDelta, outflowDelta int64) {
	if wallet == "" {
		return
	}
	bucket := s.walletBucket(wallet, bucketKey)
	bucket.inflow += inflowDelta
	bucket.outflow += outflowDelta
	if counterparty != "" {
		bucket.counterparties[counterparty] += inflowDelta + outflowDelta
	}
}

func (s *InMemoryStore) applyTokenBucket(bucketKey int64, transfer domain.TokenTransfer, programs []string, sign int64) {
	bucket := s.tokenBucket(transfer.Mint, bucketKey)
	bucket.volume += int64(transfer.Amount) * sign
	if isLiquidityProgram(programs) {
		if isPoolAddress(transfer.Destination) {
			bucket.liquidityDelta += int64(transfer.Amount) * sign
		}
		if isPoolAddress(transfer.Source) {
			bucket.liquidityDelta -= int64(transfer.Amount) * sign
		}
	}
}

func (s *InMemoryStore) applyHolderDelta(mint, wallet string, delta int64) {
	if mint == "" || wallet == "" {
		return
	}
	holders, ok := s.tokenHolders[mint]
	if !ok {
		holders = make(map[string]int64)
		s.tokenHolders[mint] = holders
	}
	current := holders[wallet]
	current += delta
	if current < 0 {
		current = 0
	}
	if current == 0 {
		delete(holders, wallet)
		return
	}
	holders[wallet] = current
}

func (s *InMemoryStore) walletBucket(wallet string, bucketKey int64) *walletBucket {
	walletMap, ok := s.walletBuckets[wallet]
	if !ok {
		walletMap = make(map[int64]*walletBucket)
		s.walletBuckets[wallet] = walletMap
	}
	bucket, ok := walletMap[bucketKey]
	if !ok {
		bucket = &walletBucket{counterparties: make(map[string]int64)}
		walletMap[bucketKey] = bucket
	}
	return bucket
}

func (s *InMemoryStore) tokenBucket(mint string, bucketKey int64) *tokenBucket {
	mintMap, ok := s.tokenBuckets[mint]
	if !ok {
		mintMap = make(map[int64]*tokenBucket)
		s.tokenBuckets[mint] = mintMap
	}
	bucket, ok := mintMap[bucketKey]
	if !ok {
		bucket = &tokenBucket{}
		mintMap[bucketKey] = bucket
	}
	return bucket
}

func timeBucket(t time.Time) int64 {
	return t.UTC().Truncate(time.Minute).Unix()
}

func isLiquidityProgram(programs []string) bool {
	for _, program := range programs {
		switch strings.ToLower(program) {
		case domain.ProgramRaydium, domain.ProgramOrca:
			return true
		}
	}
	return false
}

func isPoolAddress(address string) bool {
	addr := strings.ToUpper(strings.TrimSpace(address))
	return strings.HasPrefix(addr, "POOL") || strings.Contains(addr, "POOL_")
}
