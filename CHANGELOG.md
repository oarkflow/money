# Changelog


## Store interface update

- Added `WalletStore`, `JournalStore`, `LedgerStore`, `FXRateRepository`, `CurrencyRepository`, and composed `Store` interfaces.
- Added `MemoryStore` plus focused memory implementations for wallet, journal, ledger, FX, and currency repositories.
- Added `StoredWallet` facade backed by `WalletStore`.
- Added atomic wallet mutations with idempotency, conflict detection, optimistic version checks, multi-currency deltas, and insufficient-funds protection.
- Added store contract documentation and relational schema fragments for wallet balances, idempotency, FX rates, and currency reference data.
- Added tests for wallet store idempotency, version conflicts, overflow handling, journal/ledger/FX/currency repository behavior, and context cancellation.

## Compliance hardening update

- Added recommended `MoneyRecord` persistence shape with currency/minor/scale round-trip validation.
- Added strict JSON minor/amount/scale consistency validation.
- Added currency registry snapshot hashing and verification.
- Added deterministic audit metadata hashing and HMAC signing helpers.
- Added `FXQuote` and `ConvertFXWithQuote` for provider/quote/expiry/max-age auditable FX conversion.
- Added idempotent journal append with conflict detection.
- Added reversal journal entries and duplicate-reversal protection.
- Added journal entries accessor with defensive copies.
- Added trial balance, account balance, and reconciliation snapshot helpers.
- Strengthened journal validation to reject zero-value postings.
- Fixed fixed-point `UP`/`DOWN` rounding semantics for negative ratios to match ceiling/floor behavior.
- Added compliance, threat model, operational hardening, schema, control matrix, security policy, license, CI, Scorecard, Dependabot, and CODEOWNERS files.
- Added compliance regression tests and fuzz targets.
