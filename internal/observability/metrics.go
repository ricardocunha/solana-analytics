package observability

import (
	"sync"
	"sync/atomic"
	"time"
)

type Metrics struct {
	processed atomic.Uint64
	skipped   atomic.Uint64
	alerts    atomic.Uint64
	lastSlot  atomic.Uint64
	headSlot  atomic.Uint64

	mu        sync.RWMutex
	lastEvent time.Time
}

type Snapshot struct {
	Processed uint64    `json:"processed"`
	Skipped   uint64    `json:"skipped"`
	Alerts    uint64    `json:"alerts"`
	LastSlot  uint64    `json:"last_slot"`
	HeadSlot  uint64    `json:"head_slot"`
	LagSlots  uint64    `json:"lag_slots"`
	LastEvent time.Time `json:"last_event"`
}

func NewMetrics() *Metrics {
	return &Metrics{}
}

func (m *Metrics) RecordProcessed(slot uint64) {
	m.processed.Add(1)
	m.lastSlot.Store(slot)
	m.mu.Lock()
	m.lastEvent = time.Now().UTC()
	m.mu.Unlock()
}

func (m *Metrics) RecordSkipped() {
	m.skipped.Add(1)
}

func (m *Metrics) RecordAlert() {
	m.alerts.Add(1)
}

func (m *Metrics) RecordHeadSlot(slot uint64) {
	m.headSlot.Store(slot)
}

func (m *Metrics) Snapshot() Snapshot {
	m.mu.RLock()
	lastEvent := m.lastEvent
	m.mu.RUnlock()
	lastSlot := m.lastSlot.Load()
	headSlot := m.headSlot.Load()
	lag := uint64(0)
	if headSlot > lastSlot {
		lag = headSlot - lastSlot
	}
	return Snapshot{
		Processed: m.processed.Load(),
		Skipped:   m.skipped.Load(),
		Alerts:    m.alerts.Load(),
		LastSlot:  lastSlot,
		HeadSlot:  headSlot,
		LagSlots:  lag,
		LastEvent: lastEvent,
	}
}
