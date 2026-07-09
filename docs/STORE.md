# Store interfaces

The package exposes storage interfaces so applications can plug in PostgreSQL, MySQL, SQLite, FoundationDB, DynamoDB, CockroachDB, Redis-backed caches, event stores, or any other persistence layer without changing money arithmetic or ledger code.

## Interfaces

- `WalletStore` — atomic wallet balance mutation with idempotency and optimistic version support.
- `JournalStore` — append-only double-entry journal entries, idempotent append, reversal, sequence listing, and chain head access.
- `LedgerStore` — lightweight hash-chain storage.
- `FXRateRepository` — time-versioned FX rate persistence.
- `CurrencyRepository` — currency reference-data lookup/registration/snapshot.
- `Store` — composed interface covering all package storage purposes.

## Wallet store contract

`ApplyWalletMutation` must be atomic. Either every delta in the mutation is persisted or none are persisted. Implementations must:

1. Validate wallet ID and currency metadata.
2. Aggregate same-currency deltas with overflow checks.
3. Reject negative resulting balances unless `AllowNegative` is true.
4. Enforce `IdempotencyKey` replay semantics.
5. Return `ErrIdempotencyConflict` when the same idempotency key is reused for different business content.
6. Increment balance `Version` monotonically on every committed mutation.
7. Return `ErrVersionConflict` for optimistic-lock failures when `ExpectedVersion` is supplied.
8. Store `UpdatedAt` in UTC.

Wallet state is a materialized balance view. In regulated systems, ledger postings should remain the source of truth and wallet balances should be reconciled against the journal.

## Journal store contract

`JournalStore` implementations should persist entries append-only, ordered by `Seq`, and preserve hash-chain values exactly. Reversals must be new entries; posted entries must never be modified or deleted.

Recommended database guarantees:

- unique `id`
- unique non-empty `idempotency_key`
- unique `seq`
- unique `hash`
- foreign key from reversal to original entry
- immutable row policy or append-only table permissions
- transactionally inserted entry + postings
- periodic reconciliation against account balances

## MemoryStore

`NewMemoryStore()` provides a complete concurrency-safe in-memory reference implementation. It is useful for tests, examples, CLIs, and single-node tools. Durable financial systems should implement the interfaces on top of transactional storage.

```go
ctx := context.Background()
store := money.NewMemoryStore()
wallet, err := money.NewStoredWallet("customer-123", store, nil)
if err != nil {
    // handle error
}

err = wallet.Add(ctx, money.NewFromMinor(10000, money.USD),
    money.WithWalletIdempotencyKey("deposit-processor-event-123"),
    money.WithWalletReason("deposit"),
    money.WithWalletActor("svc-payments"),
)
```

## Durable implementation guidance

For SQL stores, wrap each mutation in a database transaction and use row locks or serializable isolation for touched wallet/currency rows. Store idempotency records in the same transaction as balance updates. For distributed stores, use conditional writes/CAS and durable idempotency records.

A production wallet mutation should normally be part of a broader workflow:

1. Verify authorization and request signature.
2. Validate idempotency key.
3. Append balanced journal entry.
4. Apply wallet balance mutation/materialized view.
5. Commit transaction.
6. Emit outbox event.
7. Reconcile asynchronously from journal postings.
