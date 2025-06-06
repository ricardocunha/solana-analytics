# Solana Analytics POC

Real-time Solana analytics pipeline: ingestion, streaming, processing, storage, caching, and a query API with a React dashboard. Everything runs in-memory so you can demo the whole thing without any infra.

## Features

- Geyser-style ingestion (file-backed stub for the POC)
- Streaming pipeline with event schemas and idempotent processing
- Transaction decoding for SPL transfers and known programs (Raydium, Orca, Jupiter)
- Wallet flow aggregation: rolling windows, inflow/outflow, top counterparties
- Token health metrics: volume, holder concentration, liquidity deltas
- Hot-path caching (in-memory; Redis in prod)
- Analytics store (in-memory; ClickHouse in prod)
- Alert engine for large transfers and DEX activity

## Architecture

Ingestion emits structured transaction events into a durable stream (Redpanda/Kafka in prod, in-memory for the POC). A processor decodes, aggregates, and pushes results into storage and cache layers.

```mermaid
graph TD
  Geyser[Geyser Plugin] -->|transactions| Stream[Redpanda / Kafka]
  Stream --> Processor[Processor Service]
  Processor --> ClickHouse[(ClickHouse)]
  Processor --> Redis[(Redis Hot Cache)]
  Processor --> Alerts[Alert Engine]
  ClickHouse --> API[Query API]
  Redis --> API
  API --> Frontend[Web Dashboard]
```

Rationale:

- Stream replay enables deterministic backfills and recovery
- Processor scales horizontally by partitioning on wallet or mint
- Storage is split: ClickHouse for historical analytics, Redis for hot reads
- Idempotency prevents double-counting on replays and reorgs

### Storage layout

ClickHouse would hold raw transactions and pre-rolled aggregates. Redis sits in front for anything the dashboard hits frequently.

```mermaid
flowchart TB
  Processor -->|batch inserts| CHRaw[(clickhouse.transactions)]
  Processor -->|rollups| CHWallet[(clickhouse.wallet_flows_1m)]
  Processor -->|rollups| CHToken[(clickhouse.token_metrics_1m)]
  Processor --> Redis[(redis hot cache)]
  CHWallet --> API
  CHToken --> API
  Redis --> API
```

ClickHouse tables (sketch):

- `transactions`: partition by month, order by `(slot, signature)`
- `wallet_flows_1m`: order by `(wallet, bucket_time)`
- `token_metrics_1m`: order by `(mint, bucket_time)`

Redis keys:

- `wallet:{address}:{window}`: cached flow summary
- `token:{mint}:{window}`: cached token metrics
- `topN:{mint}:{window}`: sorted set for holder concentration

## Quick start

```bash
# run the whole pipeline (ingest + processor + API)
go run ./cmd/pipeline
```

This uses the in-memory stream. The separate `cmd/ingest` and `cmd/processor` binaries are there for split services and real Redpanda/Kafka wiring.

## Frontend

```bash
cd frontend
npm install
npm run dev
```

Sample values for the UI:

- Wallet: `WALLET_ALPHA`
- Mint: `USDC111111111111111111111111111111111111111`

## Using a real wallet (Phantom)

Make sure Phantom is on mainnet: Settings > Developer Settings > Testnet Mode off.

Copy your address:

- Browser extension: click the Phantom icon, click your address at the top
- Mobile: tap your account name / avatar, tap the address

Then use it in the API or the frontend wallet field:

```bash
curl "http://localhost:8080/wallets/<YOUR_ADDRESS>/flows?window=1h"
```

Good to know:

- Your address is the same across mainnet/devnet/testnet, but balances are not
- Never share your seed phrase; the address itself is public

## RPC config

Default is the public mainnet endpoint:

```
SOLANA_RPC_URL=https://api.mainnet-beta.solana.com
```

It's rate-limited. For more throughput grab a key from Helius, QuickNode, Triton, or Alchemy and set it in `configs/sample.env` or export it:

```bash
export SOLANA_RPC_URL=https://mainnet.helius-rpc.com/?api-key=YOUR_KEY
```

## API

```bash
curl http://localhost:8080/health
curl "http://localhost:8080/wallets/WALLET_ALPHA/flows?window=1h"
curl "http://localhost:8080/tokens/USDC111111111111111111111111111111111111111/metrics?window=1h"
curl "http://localhost:8080/alerts?limit=10"
curl http://localhost:8080/metrics
```

## Tests

```bash
go test ./...              # backend
cd frontend && npm test    # frontend
```

## Repo layout

```
cmd/pipeline       — runs everything together (demo mode)
cmd/ingest         — ingestion loop (Geyser stub)
cmd/processor      — processor loop
cmd/api            — standalone API server
internal/ingest    — file loader + decoder
internal/processor — processing, dedup, alerts
internal/store     — analytics store interface + in-memory impl
internal/cache     — cache interface + in-memory impl
internal/stream    — bus interface + in-memory impl
frontend/          — React dashboard
```

## Design decisions (summary)

Event-driven pipeline:

- Durable stream with Redpanda/Kafka for replays and backfills
- Processor service for decoding and aggregation
- Dedicated storage layers (ClickHouse + Redis)

Analytics storage + cache:

- ClickHouse for historical analytics and time-bucketed rollups
- Redis for hot reads and top-N queries

## Production changes

- Swap the in-memory bus for Redpanda/Kafka
- Swap the store for ClickHouse with materialized views
- Swap the cache for Redis (sorted sets for top-N, rolling counters)
- Wire up real Geyser RPC ingestion with slot/commitment tracking
- Add OpenTelemetry tracing and Prometheus scraping
