# Shadow Twin Pro — Foundation Release

This repository contains a practice-only prototype adapted from the supplied Shadow Twin source archive.

## Included
- Go HTTP server and embedded responsive web interface.
- Account registration and sign-in with password hashing.
- Virtual USD balance and server-calculated position sizing.
- Simulated EURUSD, GBPUSD, XAUUSD and BTCUSD tick streams.
- Practice market orders, stop-loss/take-profit edits and manual closes.
- Shadow Twin journal comparing actual user actions with the initial plan.
- A demo rule tester that generates random price history.
- Basic security headers, request checks, rate limits and Go tests.
- Docker and Render deployment configuration.

## Not included
No broker connection, live market feed, exchange integration, deposits, withdrawals, real-money execution, AI signals, or production-grade historical backtesting.

## Before production
Replace local JSON persistence and in-memory sessions with durable managed services; add MFA, recovery, audit ledger, observability, backups, independent security testing, and broker/legal/compliance review. Keep real-money functions disabled until all controls and authorizations are in place.
