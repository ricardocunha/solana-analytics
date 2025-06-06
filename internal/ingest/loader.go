package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"os"

	"solana-poc1/internal/domain"
	"solana-poc1/internal/observability"
	"solana-poc1/internal/stream"
)

type Loader struct {
	Bus     stream.Bus
	Metrics *observability.Metrics
	Topic   string
}

func NewLoader(bus stream.Bus, metrics *observability.Metrics) *Loader {
	return &Loader{
		Bus:     bus,
		Metrics: metrics,
		Topic:   stream.TopicTransactions,
	}
}

func (l *Loader) LoadFile(ctx context.Context, path string) error {
	if l.Bus == nil {
		return errors.New("bus is nil")
	}
	payload, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var raw []domain.RawTransaction
	if err := json.Unmarshal(payload, &raw); err != nil {
		return err
	}
	var headSlot uint64
	for _, item := range raw {
		if item.Slot > headSlot {
			headSlot = item.Slot
		}
		decoded, err := domain.DecodeTransaction(item)
		if err != nil {
			continue
		}
		encoded, err := json.Marshal(decoded)
		if err != nil {
			continue
		}
		if err := l.Bus.Publish(ctx, l.Topic, decoded.Signature, encoded); err != nil {
			return err
		}
	}
	if l.Metrics != nil {
		l.Metrics.RecordHeadSlot(headSlot)
	}
	return nil
}
