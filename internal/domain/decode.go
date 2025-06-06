package domain

import (
	"errors"
	"strings"
	"time"
)

type RawTransaction struct {
	Signature string             `json:"signature"`
	Slot      uint64             `json:"slot"`
	BlockTime string             `json:"block_time"`
	EventType string             `json:"event_type"`
	FeePayer  string             `json:"fee_payer"`
	Programs  []string           `json:"programs"`
	Transfers []RawTokenTransfer `json:"transfers"`
}

type RawTokenTransfer struct {
	Mint        string `json:"mint"`
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Amount      uint64 `json:"amount"`
}

func DecodeTransaction(raw RawTransaction) (TransactionEvent, error) {
	if raw.Signature == "" {
		return TransactionEvent{}, errors.New("missing signature")
	}
	blockTime, err := time.Parse(time.RFC3339, raw.BlockTime)
	if err != nil {
		return TransactionEvent{}, err
	}
	eventType := EventType(strings.ToLower(raw.EventType))
	if eventType != EventApplied && eventType != EventReverted {
		eventType = EventApplied
	}
	transfers := make([]TokenTransfer, 0, len(raw.Transfers))
	for _, transfer := range raw.Transfers {
		transfers = append(transfers, TokenTransfer{
			Mint:        transfer.Mint,
			Source:      transfer.Source,
			Destination: transfer.Destination,
			Amount:      transfer.Amount,
		})
	}
	return TransactionEvent{
		Signature:      raw.Signature,
		Slot:           raw.Slot,
		BlockTime:      blockTime,
		EventType:      eventType,
		FeePayer:       raw.FeePayer,
		Programs:       normalizePrograms(raw.Programs),
		TokenTransfers: transfers,
	}, nil
}

func normalizePrograms(programs []string) []string {
	seen := make(map[string]struct{}, len(programs))
	normalized := make([]string, 0, len(programs))
	for _, program := range programs {
		program = strings.ToLower(strings.TrimSpace(program))
		if program == "" {
			continue
		}
		if _, ok := seen[program]; ok {
			continue
		}
		seen[program] = struct{}{}
		normalized = append(normalized, program)
	}
	return normalized
}
