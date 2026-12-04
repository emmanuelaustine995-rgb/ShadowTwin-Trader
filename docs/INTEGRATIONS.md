# Integration Boundaries

## Current status
This release is a standalone simulator. It has no external broker or market-data integration.

## Future broker adapter
A production adapter should normalize instruments, account balances, positions, orders, fills, fees, margin, market status and execution events into a provider-independent domain model. It must support idempotency, reconnect/replay, reconciliation and an auditable mapping from every internal order to the provider's order ID.

## Candidate providers
- MetaTrader 5: integration depends on broker/MetaQuotes-approved access and the broker's supported deployment model. Do not scrape terminals or store trader passwords.
- cTrader: evaluate the official Open API and its OAuth authorization model; use only the scopes granted by the account holder and broker.
- Exchanges: use official APIs, documented rate limits, signed requests and provider-specific custody/deposit controls.

## Market data
Keep quote ingestion separate from execution. Store provider, instrument mapping, timestamp, sequence where available, bid, ask and quality flags. Detect stale, crossed or missing quotes and disable order entry when data is unhealthy.

## Security and operations
Store credentials in a managed secret store, rotate them, encrypt sensitive data, scope tokens minimally, log security events without secrets, and provide disconnect/revoke controls. Never claim a connection is live until authentication, data freshness, order lifecycle and reconciliation tests pass end-to-end.
