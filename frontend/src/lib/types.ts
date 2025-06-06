export type WalletFlowSummary = {
  wallet: string
  window: string
  inflow: number
  outflow: number
  net_flow: number
  top_counterparties: { address: string; amount: number }[]
  last_updated: string
}

export type TokenMetrics = {
  mint: string
  window: string
  volume: number
  holder_count: number
  top_holder_concentration: number
  liquidity_delta: number
  last_updated: string
}

export type MetricsSnapshot = {
  processed: number
  skipped: number
  alerts: number
  last_slot: number
  head_slot: number
  lag_slots: number
  last_event: string
}

export type Alert = {
  id: string
  type: string
  severity: string
  message: string
  created_at: string
  entity: string
  metadata: Record<string, string>
}
