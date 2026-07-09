# Financial control matrix

This matrix documents controls implemented in the package and controls that must be implemented by the host system. It is intentionally explicit so teams do not mistake a value library for a complete regulated financial platform.

| Area | Package control | Host-system control required |
|---|---|---|
| Monetary representation | `Money` stores signed `int64` minor units and currency scale. | Define maximum exposure limits per currency/account to avoid business-level overflow. |
| Currency reference data | Strict currency code/scale validation, registry freeze, deterministic currency snapshot hash. | Maintain approved ISO 4217/reference-data source, maker-checker approval, effective dates, migration policy. |
| Parsing | Canonical parser rejects excess precision and malformed amounts. | Validate every external API/database input before posting or settlement. |
| Rounding | Explicit rounding modes and fixed-point/basis-point APIs. | Document product-specific rounding policy, jurisdictional tax policy, and line-vs-total rounding policy. |
| Float avoidance | Float APIs are compatibility-only; checked/fixed-point alternatives exist. | Ban float APIs in audited flows using code review/static checks. |
| FX | Decimal-scale normalization, fixed-point rates, timestamped rates, auditable `FXQuote`. | Use approved rate providers, source quote IDs, max-age policy, fallback policy, and reconciliation with treasury/provider statements. |
| Persistence | `MoneyRecord` supports currency/minor/scale column storage. | Enforce schema constraints, append-only journals, database backups, retention, WORM/immutability where required. |
| Ledger | Balanced double-entry postings per currency, idempotency, reversal entries, hash-chain verification. | Persist journal entries durably, run reconciliation jobs, restrict manual adjustment, review/approval workflows. |
| Audit evidence | Deterministic metadata hashing and HMAC signing helper. | Store actor, source, request ID, approvals, reason codes, IP/device/session evidence, and KMS/HSM-managed keys. |
| Supply chain | CI, race/vet/fuzz/govulncheck workflow, Scorecard workflow, Dependabot config. | Require branch protection, signed tags/releases, SBOM/provenance publication, dependency review. |
| Security | No cardholder data handling inside package. | PCI DSS/SOC/ISO access control, logging, segmentation, secrets management, incident response. |
| Compliance reporting | Reconciliation snapshot structures and control assessment helper. | Map controls to auditor evidence, retain reports, perform independent control testing. |

## Release gate

Before publishing a release, run:

```bash
go test ./...
go test -race ./...
go vet ./...
go test ./... -run '^Fuzz' -fuzz=FuzzParseCanonicalMoney -fuzztime=60s
go test ./... -run '^Fuzz' -fuzz=FuzzProtoMoneyRoundTrip -fuzztime=60s
govulncheck ./...
```

## Runtime gate

At service startup:

1. Load approved currency/reference data.
2. Call `FreezeCurrencyRegistry()`.
3. Capture and persist `NewCurrencySnapshot().Hash` with release/version metadata.
4. Reject writes unless journal storage is append-only and idempotency is enabled.
5. Require every external transaction to supply a stable idempotency key.
6. Require every FX conversion to reference provider, quote ID, timestamp, and max-age policy.

## Storage controls

| Control | Package support | Host responsibility |
| --- | --- | --- |
| Atomic wallet mutation | `WalletStore.ApplyWalletMutation`, `MemoryWalletStore` reference implementation | Use database transactions/conditional writes in durable stores |
| Idempotent balance updates | Wallet mutation `IdempotencyKey` and `ErrIdempotencyConflict` | Persist idempotency records with balance updates |
| Optimistic balance concurrency | `ExpectedVersion` and `ErrVersionConflict` | Lock rows or use CAS/serializable isolation |
| Append-only journal storage | `JournalStore` interface and `JournalLedger` validation | Enforce immutable rows and transactionally insert postings |
| Reconciliation | `ReconcileJournal`, journal/account balance helpers | Schedule reconciliation and alert on drift |
