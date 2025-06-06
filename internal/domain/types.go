package domain

import "time"

const (
	ProgramSPLToken = "spl-token"
	ProgramRaydium  = "raydium"
	ProgramOrca     = "orca"
	ProgramJupiter  = "jupiter"
)

type EventType string

const (
	EventApplied  EventType = "applied"
	EventReverted EventType = "reverted"
)

type TransactionEvent struct {
	Signature      string
	Slot           uint64
	BlockTime      time.Time
	EventType      EventType
	FeePayer       string
	Programs       []string
	TokenTransfers []TokenTransfer
}

type TokenTransfer struct {
	Mint        string
	Source      string
	Destination string
	Amount      uint64
}

type Counterparty struct {
	Address string `json:"address"`
	Amount  uint64 `json:"amount"`
}

type WalletFlowSummary struct {
	Wallet            string         `json:"wallet"`
	Window            time.Duration  `json:"window"`
	Inflow            uint64         `json:"inflow"`
	Outflow           uint64         `json:"outflow"`
	NetFlow           int64          `json:"net_flow"`
	TopCounterparties []Counterparty `json:"top_counterparties"`
	LastUpdated       time.Time      `json:"last_updated"`
}

type TokenMetrics struct {
	Mint                   string        `json:"mint"`
	Window                 time.Duration `json:"window"`
	Volume                 uint64        `json:"volume"`
	HolderCount            int           `json:"holder_count"`
	TopHolderConcentration float64       `json:"top_holder_concentration"`
	LiquidityDelta         int64         `json:"liquidity_delta"`
	LastUpdated            time.Time     `json:"last_updated"`
}

type Alert struct {
	ID        string            `json:"id"`
	Type      string            `json:"type"`
	Severity  string            `json:"severity"`
	Message   string            `json:"message"`
	CreatedAt time.Time         `json:"created_at"`
	Entity    string            `json:"entity"`
	Metadata  map[string]string `json:"metadata"`
}
