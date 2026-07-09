# Compliance boundary and financial-readiness statement

This package is hardened to support financial applications as a deterministic money value, FX, tax/fee, and ledger primitive library. It is not a standalone compliance certification and cannot make a host system PCI DSS, SOC 2, ISO 27001, IFRS, GAAP, PSD2, AML/KYC, or tax-compliant by itself.

Compliance requires the complete environment: identity, access control, segregation of duties, database immutability, backups, DR, key management, monitoring, incident response, change control, evidence retention, legal/regulatory policy, and independent audit.

## In scope for this package

- Fixed-point monetary value representation using signed `int64` minor units.
- Currency-aware arithmetic and comparison.
- Strict canonical parsing with no silent precision truncation.
- Overflow-aware constructors and operations.
- Explicit rounding modes and basis-point percentage APIs.
- FX conversion with source/target decimal-scale normalization.
- Auditable `FXQuote` wrapper with provider, quote ID, timestamp, expiry, max-age validation, and audit hash.
- Canonical JSON/text/SQL serialization.
- Recommended `MoneyRecord` persistence shape: currency, minor, scale.
- Tax and fee calculation primitives.
- Balanced double-entry journal validation per currency.
- Idempotent journal append semantics.
- Reversal entries instead of mutation/correction in place.
- Tamper-evident journal hash-chain verification.
- Reconciliation snapshots and trial-balance helpers.
- Currency registry freeze and deterministic currency snapshot hash.
- Deterministic metadata hashing and optional HMAC signing helper.
- CI/security project hygiene files.

## Out of scope

- Payment card data storage or processing.
- User authentication, authorization, MFA, and access review.
- Segregation of duties / maker-checker workflows.
- KYC, AML, sanctions, fraud, chargeback, and dispute handling.
- Tax jurisdiction determination, tax filing, and legal tax advice.
- IFRS/GAAP accounting policy selection.
- Database immutability, encryption at rest, backups, DR, retention, and WORM storage.
- External audit evidence collection beyond package-level hashes.
- Production monitoring, alerting, incident response, and operations.

## Required host controls

1. Persist money as separate `currency_code`, `minor_amount`, and `scale` fields.
2. Freeze currency reference data after approved startup loading.
3. Store currency snapshot hash with service release/commit metadata.
4. Use checked constructors and strict parsers at every boundary.
5. Prohibit `NewFromFloat` and `Percent(float64)` in posted-money paths.
6. Require idempotency keys for every externally-triggered monetary write.
7. Persist journal entries and postings append-only.
8. Correct posted transactions with reversal entries only.
9. Persist FX provider, quote ID, timestamp, expiry, and max-age policy for every FX conversion.
10. Run reconciliation from immutable journal postings, not mutable balances.
11. Store audit metadata and its hash/signature with actor, source, request ID, approval, and reason.
12. Protect HMAC/signing keys with KMS/HSM/secret-manager rotation.
13. Use CI gates: tests, race, vet, fuzz, vulnerability scanning, branch protection, signed tags, SBOM/provenance.

See:

- `docs/CONTROL_MATRIX.md`
- `docs/OPERATIONAL_HARDENING.md`
- `docs/SCHEMA.sql`
- `docs/THREAT_MODEL.md`
