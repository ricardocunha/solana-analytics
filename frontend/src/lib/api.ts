import type { Alert, MetricsSnapshot, TokenMetrics, WalletFlowSummary } from './types'

const API_BASE = import.meta.env.VITE_API_BASE ?? 'http://localhost:8080'

async function fetchJSON<T>(path: string): Promise<T> {
  const response = await fetch(`${API_BASE}${path}`)
  if (!response.ok) {
    throw new Error(`Request failed: ${response.status}`)
  }
  return (await response.json()) as T
}

export async function getWalletFlow(wallet: string, window: string): Promise<WalletFlowSummary> {
  return fetchJSON(`/wallets/${wallet}/flows?window=${encodeURIComponent(window)}`)
}

export async function getTokenMetrics(mint: string, window: string): Promise<TokenMetrics> {
  return fetchJSON(`/tokens/${mint}/metrics?window=${encodeURIComponent(window)}`)
}

export async function getMetricsSnapshot(): Promise<MetricsSnapshot> {
  return fetchJSON('/metrics')
}

export async function getAlerts(limit = 8): Promise<{ alerts: Alert[] }> {
  return fetchJSON(`/alerts?limit=${limit}`)
}
