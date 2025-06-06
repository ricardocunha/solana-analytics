package processor

import (
	"fmt"
	"strings"
	"time"

	"solana-poc1/internal/domain"
)

type AlertEngine interface {
	Evaluate(event domain.TransactionEvent) []domain.Alert
}

type SimpleAlertEngine struct {
	LargeTransfer uint64
	Programs      map[string]string
}

func NewSimpleAlertEngine() *SimpleAlertEngine {
	return &SimpleAlertEngine{
		LargeTransfer: 500_000,
		Programs: map[string]string{
			domain.ProgramRaydium: "liquidity_move",
			domain.ProgramOrca:    "liquidity_move",
			domain.ProgramJupiter: "aggregator_swap",
		},
	}
}

func (e *SimpleAlertEngine) Evaluate(event domain.TransactionEvent) []domain.Alert {
	if event.EventType != domain.EventApplied {
		return nil
	}
	alerts := make([]domain.Alert, 0, 2)
	programAlerts := programAlertTypes(event.Programs, e.Programs)
	for _, transfer := range event.TokenTransfers {
		if transfer.Amount >= e.LargeTransfer {
			alerts = append(alerts, domain.Alert{
				ID:        fmt.Sprintf("%s:large-transfer:%s", event.Signature, transfer.Mint),
				Type:      "large_transfer",
				Severity:  "high",
				Message:   fmt.Sprintf("%s moved %d of %s", transfer.Source, transfer.Amount, transfer.Mint),
				CreatedAt: time.Now().UTC(),
				Entity:    transfer.Mint,
				Metadata: map[string]string{
					"source":      transfer.Source,
					"destination": transfer.Destination,
					"amount":      fmt.Sprintf("%d", transfer.Amount),
				},
			})
		}
		for _, alertType := range programAlerts {
			alerts = append(alerts, domain.Alert{
				ID:        fmt.Sprintf("%s:%s:%s", event.Signature, alertType, transfer.Mint),
				Type:      alertType,
				Severity:  "medium",
				Message:   fmt.Sprintf("%s activity on %s", alertType, transfer.Mint),
				CreatedAt: time.Now().UTC(),
				Entity:    transfer.Mint,
				Metadata: map[string]string{
					"programs": strings.Join(event.Programs, ","),
					"amount":   fmt.Sprintf("%d", transfer.Amount),
				},
			})
		}
	}
	return alerts
}

func programAlertTypes(programs []string, mapping map[string]string) []string {
	seen := make(map[string]struct{})
	results := make([]string, 0, len(programs))
	for _, program := range programs {
		program = strings.ToLower(program)
		if alertType, ok := mapping[program]; ok {
			if _, exists := seen[alertType]; exists {
				continue
			}
			seen[alertType] = struct{}{}
			results = append(results, alertType)
		}
	}
	return results
}
