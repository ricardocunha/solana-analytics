import { useCallback, useEffect, useMemo, useState } from 'react'
import {
  getAlerts,
  getMetricsSnapshot,
  getTokenMetrics,
  getWalletFlow
} from './lib/api'
import type { Alert, MetricsSnapshot, TokenMetrics, WalletFlowSummary } from './lib/types'
import './styles/index.css'

const defaultWallet = 'WALLET_ALPHA'
const defaultMint = 'USDC111111111111111111111111111111111111111'

const formatNumber = (value: number | undefined) =>
  value === undefined ? '—' : value.toLocaleString('en-US')

function App() {
  const [wallet, setWallet] = useState(defaultWallet)
  const [mint, setMint] = useState(defaultMint)
  const [timeWindow, setTimeWindow] = useState('1h')
  const [walletFlow, setWalletFlow] = useState<WalletFlowSummary | null>(null)
  const [tokenMetrics, setTokenMetrics] = useState<TokenMetrics | null>(null)
  const [metrics, setMetrics] = useState<MetricsSnapshot | null>(null)
  const [alerts, setAlerts] = useState<Alert[]>([])
  const [status, setStatus] = useState('')

  const refresh = useCallback(async () => {
    setStatus('Refreshing data…')
    try {
      const [flow, token] = await Promise.all([
        getWalletFlow(wallet, timeWindow),
        getTokenMetrics(mint, timeWindow)
      ])
      setWalletFlow(flow)
      setTokenMetrics(token)
      setStatus('')
    } catch (error) {
      setStatus(error instanceof Error ? error.message : 'Request failed')
    }
  }, [wallet, mint, timeWindow])

  useEffect(() => {
    refresh()
  }, [refresh])

  useEffect(() => {
    let mounted = true
    const poll = async () => {
      try {
        const [snapshot, alertPayload] = await Promise.all([
          getMetricsSnapshot(),
          getAlerts(8)
        ])
        if (!mounted) return
        setMetrics(snapshot)
        setAlerts(alertPayload.alerts)
      } catch (error) {
        if (!mounted) return
        setStatus(error instanceof Error ? error.message : 'Metrics fetch failed')
      }
    }
    poll()
    const id = window.setInterval(poll, 8000)
    return () => {
      mounted = false
      window.clearInterval(id)
    }
  }, [])

  const topCounterparties = useMemo(() => walletFlow?.top_counterparties ?? [], [walletFlow])

  return (
    <div className="app">
      <div className="hero">
        <div>
          <p className="eyebrow">Solana analytics POC</p>
          <h1>Realtime wallet and token intelligence</h1>
          <p className="subtitle">
            Streaming pipeline demo with ingestion, processor, ClickHouse-ready
            analytics, Redis-style caching, and smart alerts.
          </p>
        </div>
        <div className="hero-card">
          <h3>Pipeline health</h3>
          <div className="metric-grid">
            <Metric label="Processed" value={formatNumber(metrics?.processed)} />
            <Metric label="Skipped" value={formatNumber(metrics?.skipped)} />
            <Metric label="Lag (slots)" value={formatNumber(metrics?.lag_slots)} />
            <Metric label="Alerts" value={formatNumber(metrics?.alerts)} />
          </div>
          <p className="timestamp">Last event: {metrics?.last_event ?? '—'}</p>
        </div>
      </div>

      <section className="panel">
        <header>
          <h2>Live queries</h2>
          <p>Adjust wallets, tokens, and windows to simulate on-demand analytics.</p>
        </header>
        <div className="form-grid">
          <label>
            Wallet
            <input
              value={wallet}
              onChange={(event) => setWallet(event.target.value)}
              placeholder="Wallet address"
            />
          </label>
          <label>
            Token mint
            <input
              value={mint}
              onChange={(event) => setMint(event.target.value)}
              placeholder="Token mint"
            />
          </label>
          <label>
            Window
            <input
              value={timeWindow}
              onChange={(event) => setTimeWindow(event.target.value)}
              placeholder="e.g. 30m, 1h"
            />
          </label>
          <button type="button" onClick={refresh}>
            Refresh
          </button>
        </div>
        {status && <p className="status">{status}</p>}
      </section>

      <section className="grid">
        <div className="panel">
          <h3>Wallet flow</h3>
          <div className="metric-grid">
            <Metric label="Inflow" value={formatNumber(walletFlow?.inflow)} />
            <Metric label="Outflow" value={formatNumber(walletFlow?.outflow)} />
            <Metric label="Net flow" value={formatNumber(walletFlow?.net_flow)} />
          </div>
          <div className="list">
            <p className="list-title">Top counterparties</p>
            {topCounterparties.length === 0 ? (
              <p className="muted">No activity yet.</p>
            ) : (
              topCounterparties.map((entry) => (
                <div key={entry.address} className="list-item">
                  <span>{entry.address}</span>
                  <span>{entry.amount.toLocaleString('en-US')}</span>
                </div>
              ))
            )}
          </div>
        </div>

        <div className="panel">
          <h3>Token metrics</h3>
          <div className="metric-grid">
            <Metric label="Volume" value={formatNumber(tokenMetrics?.volume)} />
            <Metric label="Holders" value={formatNumber(tokenMetrics?.holder_count)} />
            <Metric
              label="Top holder"
              value={
                tokenMetrics
                  ? `${(tokenMetrics.top_holder_concentration * 100).toFixed(2)}%`
                  : '—'
              }
            />
            <Metric label="Liquidity delta" value={formatNumber(tokenMetrics?.liquidity_delta)} />
          </div>
        </div>
      </section>

      <section className="panel">
        <h3>Smart alerts</h3>
        {alerts.length === 0 ? (
          <p className="muted">No alerts yet. Try bumping the ingest interval.</p>
        ) : (
          <div className="alerts">
            {alerts.map((alert) => (
              <div key={alert.id} className="alert">
                <div>
                  <p className="alert-type">{alert.type}</p>
                  <p className="alert-message">{alert.message}</p>
                </div>
                <div className="alert-meta">
                  <span>{alert.severity}</span>
                  <span>{alert.entity}</span>
                </div>
              </div>
            ))}
          </div>
        )}
      </section>
    </div>
  )
}

function Metric({ label, value }: { label: string; value: string }) {
  return (
    <div className="metric">
      <span className="metric-label">{label}</span>
      <span className="metric-value">{value}</span>
    </div>
  )
}

export default App
