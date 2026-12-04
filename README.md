# Shadow Twin Pro

An early-stage trading-workspace foundation evolved from the supplied Shadow Twin prototype.

> **Practice simulation only.** This version uses generated random prices, virtual funds and simplified fills. It is not connected to MT5, cTrader, an exchange, a broker, or live market data. Do not use it for real-money decisions.

## Run locally

Requires Go 1.24 or newer.

```sh
go test ./...
go run .
```

Open `http://localhost:8080`. Create a username (3–24 lowercase letters, digits or `_`) and a password of at least 12 characters.

## Current capabilities

- Username/password registration and sign-in.
- Server-side virtual account and position sizing.
- Simulated EURUSD, GBPUSD, XAUUSD and BTCUSD prices.
- Practice market buy/sell, stop-loss, take-profit, manual close and modification.
- Shadow Twin comparison against the first stop and target captured when a trade opens.
- A simple rule test against newly generated random history.
- Responsive trading-workspace interface.

## Project documentation

- `docs/ARCHITECTURE.md` — proposed production architecture, data model, security model and staged delivery plan.
- `docs/INTEGRATIONS.md` — broker and market-data integration requirements.
- `docs/RELEASE-NOTES.md` — foundation release notes.

## Deployment

The server reads `PORT` and binds to `0.0.0.0:$PORT` when provided. Set `TRUST_PROXY_TLS=true` only when the hosting platform terminates HTTPS, rejects public plain HTTP, and forwards requests over a protected internal network. The `/health` endpoint reports `status=ok`, `mode=simulation`, and `broker=not_connected`; it is not a database or broker health check.

## Prototype limitations

- No live market data, broker connectivity, MT5 bridge, exchange connection, deposits, withdrawals or real-money orders.
- Prices are generated randomly; the strategy test is not a historical backtest and has no predictive value.
- Simplified fills omit real slippage, liquidity, partial fills, rejections, commissions, swaps and market gaps.
- Account state is a local JSON file; ephemeral hosting storage may lose it.
- Sessions are in memory and are invalidated by a process restart.
- No MFA, password recovery, account verification, durable audit ledger, backup/restore workflow or independent penetration test.
- Not designed for multi-instance deployment or high availability.
- No AI-generated trading signals are implemented in this release.

**Real-money functionality must remain disabled** until broker contracts, licensing and compliance reviews, security assessment, operational controls, reconciled accounting and independent execution testing are complete. This code is not a brokerage and does not establish permission to provide regulated services.
