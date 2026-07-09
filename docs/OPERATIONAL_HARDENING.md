# Operational hardening guide

## Database schema

For balances, invoices, ledger postings, and settlement records, prefer separate columns:

```sql
currency_code CHAR(3) NOT NULL,
minor_amount  BIGINT  NOT NULL,
scale         SMALLINT NOT NULL,
CHECK (currency_code REGEXP '^[A-Z][A-Z0-9]{2,11}$'),
CHECK (scale BETWEEN 0 AND 18)
```

For append-only journal storage, do not update or delete posted entries. Use reversal entries instead.

## Idempotency

Every externally-triggered monetary write should include:

- `idempotency_key`
- source system
- request ID / correlation ID
- actor / service principal
- timestamp
- signed request or authenticated session reference

Use `JournalLedger.AppendIdempotent` semantics in the persistence layer: the same key with the same business fingerprint returns the original entry; the same key with different content fails.

## Reversals

Never mutate a posted entry to correct money. Create a reversing entry that swaps debit/credit sides and references the original transaction ID.

## Reconciliation

At minimum, reconcile:

- journal chain verification
- trial balance debit = credit per currency
- cash/bank/processor accounts against provider statements
- wallet/account balances against posted journal derivation
- FX settlement against quote/provider records
- tax/fee reports against configured policy versions

## Key management

`SignAuditHash` is intentionally key-provider agnostic. Use a KMS/HSM/secret-manager key and rotate it by version. Store key ID/version next to the signature. Never hard-code HMAC keys.

## Retention and evidence

Persist:

- currency snapshot hash
- release commit/tag
- schema version
- ledger head hash
- reconciliation report hash
- FX quote audit hash
- approval metadata hash

These are evidence anchors, not a replacement for full audit logs.
