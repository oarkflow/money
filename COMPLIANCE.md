# Compliance boundary

This package can be used as one component inside financial software, but it is not a compliance certification.

## In scope

- Fixed-point monetary value representation.
- Currency-aware arithmetic.
- Strict amount parsing.
- Overflow-aware constructors and operations.
- FX scale normalization.
- Canonical JSON/text/SQL serialization.
- Tax and fee calculation primitives.
- Balanced double-entry journal validation primitive.
- Tamper-evident hash-chain sealing primitive.

## Out of scope

- Payment card data handling and PCI DSS controls.
- User authentication, authorization, and segregation of duties.
- KYC/AML/sanctions screening.
- Tax jurisdiction determination and filing.
- IFRS/GAAP policy enforcement.
- Database immutability, backups, DR, key management, and retention.
- External audit evidence and operational controls.

## Recommended control mapping

- Use checked constructors and strict parsers at all API/database boundaries.
- Persist journal postings append-only.
- Enforce idempotency keys for all external transaction requests.
- Use immutable audit metadata: actor, source, request id, correlation id, timestamp, reason, and approval state.
- Recompute balances from postings during reconciliation.
- Version FX/tax reference data with effective timestamps and approval workflows.
- Sign releases and generate SBOM/provenance in CI before publishing.
