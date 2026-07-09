# Security policy

## Supported versions

The current main branch is the supported development line until tagged releases are published.

## Reporting vulnerabilities

Report vulnerabilities privately to the maintainer instead of opening a public issue. Include reproduction steps, affected APIs, expected impact, and suggested mitigation where possible.

## Security posture

This package avoids floating-point storage and includes strict parsing, overflow checks, safe JSON quoting, canonical serialization, race-tested registry/wallet behavior, fixed-point FX, idempotent balanced journal primitives, reversal support, deterministic audit hashing, and tamper-evident hash-chain verification.

## Not handled by this package

This package does not process cardholder data and does not by itself provide PCI DSS, SOC 2, ISO 27001, IFRS, GAAP, PSD2, AML/KYC, tax, or operational compliance. Those require system-level controls outside a value library.

## Release security checklist

Before tagging:

```bash
go test ./...
go test -race ./...
go vet ./...
go test ./... -run '^Fuzz' -fuzz=FuzzParseCanonicalMoney -fuzztime=60s
go test ./... -run '^Fuzz' -fuzz=FuzzProtoMoneyRoundTrip -fuzztime=60s
govulncheck ./...
```

Recommended release controls:

- branch protection and required reviews
- signed commits/tags
- SBOM generation
- SLSA/provenance generation
- dependency review
- vulnerability disclosure process
