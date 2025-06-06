import { render, screen, waitFor } from '@testing-library/react'
import { vi } from 'vitest'
import App from '../App'

const mockResponse = (data: unknown) =>
  Promise.resolve({
    ok: true,
    json: () => Promise.resolve(data)
  })

describe('App', () => {
  beforeEach(() => {
    vi.stubGlobal('fetch', vi.fn((input) => {
      const url = String(input)
      if (url.includes('/wallets/')) {
        return mockResponse({
          wallet: 'WALLET_ALPHA',
          window: '1h',
          inflow: 100,
          outflow: 50,
          net_flow: 50,
          top_counterparties: [],
          last_updated: new Date().toISOString()
        }) as never
      }
      if (url.includes('/tokens/')) {
        return mockResponse({
          mint: 'USDC',
          window: '1h',
          volume: 120,
          holder_count: 2,
          top_holder_concentration: 0.6,
          liquidity_delta: 30,
          last_updated: new Date().toISOString()
        }) as never
      }
      if (url.includes('/metrics')) {
        return mockResponse({
          processed: 10,
          skipped: 1,
          alerts: 2,
          last_slot: 120,
          head_slot: 130,
          lag_slots: 10,
          last_event: new Date().toISOString()
        }) as never
      }
      if (url.includes('/alerts')) {
        return mockResponse({ alerts: [] }) as never
      }
      return mockResponse({}) as never
    }))
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('renders the dashboard and fetches metrics', async () => {
    render(<App />)

    expect(screen.getByText(/Realtime wallet and token intelligence/i)).toBeInTheDocument()
    await waitFor(() => expect(global.fetch).toHaveBeenCalled())
    expect(screen.getByText(/Pipeline health/i)).toBeInTheDocument()
  })
})
