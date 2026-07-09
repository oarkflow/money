# Threat model

## Assets

- Minor-unit money amounts
- Currency and FX reference data
- Journal postings and ledger head hash
- Audit metadata hashes and signatures
- Release artifacts and source code

## Primary threats and controls

| Threat | Package mitigation | Required host mitigation |
|---|---|---|
| Silent precision loss | Strict parser rejects excess fractional digits. | Reject non-canonical API payloads. |
| Float rounding drift | Fixed-point APIs and basis-point percentage APIs. | Ban float APIs in posted-money flows. |
| Currency mismatch | Arithmetic checks currency code and scale. | Use approved reference-data lifecycle. |
| FX scale error | Conversion normalizes source/target decimals and rate precision. | Store provider quote ID and approved max-age policy. |
| Ledger tampering | Hash-chain verification and reversal-only correction model. | Durable append-only storage and access controls. |
| Duplicate processing | Idempotent journal append detects conflict. | Persist idempotency records transactionally. |
| Audit metadata mutation | Deterministic metadata hashing and HMAC helper. | KMS/HSM key management and immutable log retention. |
| Supply-chain compromise | CI, fuzz/race/vet, Scorecard, Dependabot config. | Branch protection, signed releases, SBOM/provenance. |

## Assumptions

- Callers persist journal entries transactionally.
- Callers do not mutate posted entries in storage.
- Callers define account types and accounting policy outside this package.
- Callers store audit metadata; this package stores only its cryptographic fingerprint.
