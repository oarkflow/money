# Security policy

## Supported versions

The current main branch is the supported development line until tagged releases are published.

## Reporting vulnerabilities

Report vulnerabilities privately to the maintainer instead of opening a public issue. Include reproduction steps, affected APIs, expected impact, and any suggested mitigation.

## Security posture

This package avoids floating-point storage and includes strict parsing, overflow checks, safe JSON quoting, canonical SQL/text serialization, race-tested registry/wallet operations, and tamper-evident ledger primitives.

This package does not by itself provide PCI DSS, SOC 2, ISO 27001, IFRS, GAAP, PSD2, AML/KYC, or tax compliance. Those require system-level controls outside a value library.
