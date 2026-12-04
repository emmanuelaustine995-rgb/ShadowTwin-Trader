# Shadow Twin Pro — Technical Architecture

**Product direction:** a broker-connected workspace first, with any future own-brokerage capability separated behind the required licensing, partner contracts and regulated operating model. **Audience:** beginners through professional traders. **Current implementation:** practice-only prototype.

## Principles
1. Execution correctness before visual features or AI claims.
2. One canonical ledger for cash, positions, fees and adjustments.
3. Broker adapters isolate vendor APIs from the product domain.
4. AI outputs must be explainable, timestamped and uncertainty-aware; the trader retains control.
5. Risk controls run server-side and cannot be bypassed by the browser or AI.
6. Simulation, demo and live environments are visibly and technically separate.

## Target services
- Web/mobile clients: responsive TypeScript application, accessible UI, localization and secure session handling.
- Identity: account lifecycle, MFA, device/session management, recovery and role-based authorization.
- API gateway: authentication, request validation, quotas, idempotency and audit correlation.
- Trading domain: orders, positions, fills, account state, risk checks and provider-neutral interfaces.
- Broker adapters: one isolated adapter per approved broker/provider.
- Market data: quote ingestion, normalization, quality checks, candle aggregation and WebSocket fan-out.
- Ledger: append-only cash and execution events with reconciliation.
- Risk engine: pre-trade exposure, margin, daily loss, drawdown and emergency suspension.
- Analytics: performance attribution, journal, behavioural metrics and strategy research.
- AI services: research summaries and explainable assistance; no autonomous execution by default.
- Persistence: PostgreSQL for durable transactional data, Redis for ephemeral coordination/cache, object storage for exports and audit archives.
- Observability: metrics, traces, structured logs, alerting, backups and incident response.

## Core data model
Users, identities, sessions, broker connections, accounts, instruments, quote snapshots, orders, executions, positions, ledger entries, risk limits, alerts, strategy versions, backtest runs, journal plans, twin simulations, AI explanations and audit events. Every monetary or execution event must carry currency, precision, source, timestamp and idempotency key.

## Order lifecycle
1. Authenticate the account owner and verify provider authorization.
2. Validate instrument status, trading permissions, market freshness and account mode.
3. Apply server-side risk and margin checks.
4. Persist an idempotent order intent before submitting externally.
5. Submit through the selected adapter and record provider acknowledgement.
6. Consume execution updates, deduplicate and reconcile partial/full fills.
7. Update positions and ledger atomically from normalized events.
8. Notify the client and retain immutable audit history.
9. On disconnect, reconcile open orders and balances before re-enabling trading.

## Shadow Twin
At order-plan creation, snapshot the thesis, entry context, initial stop, target, size, risk and timestamp. The twin runs a separate, clearly hypothetical path under documented assumptions. Compare the actual trader's changes and outcome with the original plan without presenting the counterfactual as a real fill or guaranteed result. Record data source, spread, fees, slippage assumptions and missing-data flags.

## Risk controls
Per-trade risk limits, max concurrent exposure, instrument concentration, leverage and margin thresholds, daily loss and rolling drawdown limits, stale-price lockout, kill switch, close-only mode and emergency broker disconnect. Enforce limits on the server and test adversarially.

## AI and research
AI may summarize news, explain indicators, critique a user-authored plan, surface uncertainty and coach journal habits. Every output should cite data timestamps and distinguish facts from inference. Never promise returns or silently place orders. Backtests require real timestamped historical data, costs, spread, slippage, corporate actions where relevant, out-of-sample periods and overfitting controls. The current random-history tester is not a historical backtest.

## Security
Use TLS end-to-end, MFA, least privilege, managed secrets, encryption at rest, secure cookies, CSRF protection, strict input validation, rate limits, dependency scanning, threat modelling, independent penetration tests and a tested incident response plan. Separate tenant data and broker credentials. Never store broker passwords when OAuth/token authorization is available.

## Delivery stages
1. Secure simulation foundation (this repository).
2. Durable accounts, ledger, audit, monitoring and recovery.
3. Broker sandbox integrations with authorization, reconciliation and failure testing.
4. Read-only market data and portfolio analytics.
5. Restricted live execution only after provider contracts, legal/compliance approval, independent security review and operational readiness.
6. Advanced research, AI assistance and copy/social features with transparent risk and suitability controls.

## Explicit non-goals for this release
No live orders, custody, deposits, withdrawals, investment advice, autonomous AI trading or brokerage service.
