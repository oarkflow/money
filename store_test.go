package money

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMemoryWalletStoreAtomicIdempotentMutation(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryWalletStore()
	wallet, err := NewStoredWallet("wallet-1", store, nil)
	if err != nil {
		t.Fatalf("NewStoredWallet: %v", err)
	}

	deposit := NewFromMinor(10000, USD)
	res, err := wallet.Apply(ctx, deposit, WithWalletIdempotencyKey("deposit-1"), WithWalletReason("deposit"), WithWalletActor("test"))
	if err != nil {
		t.Fatalf("deposit: %v", err)
	}
	if len(res.Balances) != 1 || res.Balances[0].Version != 1 || !res.Balances[0].Balance.Equals(deposit) {
		t.Fatalf("unexpected deposit result: %+v", res.Balances)
	}

	retry, err := wallet.Apply(ctx, deposit, WithWalletIdempotencyKey("deposit-1"), WithWalletReason("deposit"), WithWalletActor("test"))
	if err != nil {
		t.Fatalf("idempotent retry: %v", err)
	}
	if !retry.AlreadyApplied || retry.MutationHash != res.MutationHash {
		t.Fatalf("expected idempotent replay: %+v", retry)
	}

	_, err = wallet.Apply(ctx, NewFromMinor(20000, USD), WithWalletIdempotencyKey("deposit-1"), WithWalletReason("deposit"), WithWalletActor("test"))
	if !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("expected idempotency conflict, got %v", err)
	}

	if err := wallet.Sub(ctx, NewFromMinor(2500, USD), WithWalletIdempotencyKey("withdraw-1")); err != nil {
		t.Fatalf("withdraw: %v", err)
	}
	balance, err := wallet.Balance(ctx, USD)
	if err != nil {
		t.Fatalf("balance: %v", err)
	}
	if want := NewFromMinor(7500, USD); !balance.Equals(want) {
		t.Fatalf("balance=%v want=%v", balance, want)
	}

	if err := wallet.Sub(ctx, NewFromMinor(7600, USD)); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("expected insufficient funds, got %v", err)
	}
}

func TestMemoryWalletStoreApplyManyAndVersionConflict(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	wallet, err := NewStoredWallet("wallet-multi", store, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = wallet.ApplyMany(ctx, []Money{NewFromMinor(100, USD), NewFromMinor(500, JPY)}, WithWalletIdempotencyKey("fund"))
	if err != nil {
		t.Fatalf("apply many: %v", err)
	}
	balances, err := wallet.Balances(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(balances) != 2 {
		t.Fatalf("balances=%d want=2", len(balances))
	}
	_, err = wallet.Apply(ctx, NewFromMinor(1, USD), WithWalletExpectedVersion(99))
	if !errors.Is(err, ErrVersionConflict) {
		t.Fatalf("expected version conflict, got %v", err)
	}
}

func TestMemoryWalletStoreAggregatedDeltaOverflowReturnsError(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryWalletStore()
	_, err := store.ApplyWalletMutation(ctx, WalletMutation{
		WalletID:      "wallet-overflow",
		AllowNegative: true,
		Deltas: []Money{
			NewFromMinor(maxInt64, USD),
			NewFromMinor(1, USD),
		},
	})
	if !errors.Is(err, ErrOverflow) {
		t.Fatalf("expected overflow, got %v", err)
	}
}

func TestMemoryStoreJournalLedgerFXCurrency(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()

	rate, err := NewFXRate(USD, JPY, 1500000, 4, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetFXRate(ctx, rate); err != nil {
		t.Fatalf("set fx: %v", err)
	}
	gotRate, ok, err := store.GetLatestFXRate(ctx, USD, JPY)
	if err != nil || !ok || gotRate.Rate != rate.Rate {
		t.Fatalf("latest rate ok=%v rate=%+v err=%v", ok, gotRate, err)
	}

	entry := JournalEntry{
		ID:             "store-journal-1",
		IdempotencyKey: "idem-journal-1",
		Description:    "cash sale",
		CreatedBy:      "unit-test",
		Postings: []Posting{
			{AccountID: "cash", Side: Debit, Amount: NewFromMinor(10000, USD)},
			{AccountID: "revenue", Side: Credit, Amount: NewFromMinor(10000, USD)},
		},
	}
	stored, err := store.AppendJournalEntryIdempotent(ctx, entry)
	if err != nil {
		t.Fatalf("append journal: %v", err)
	}
	if stored.Seq != 1 || stored.Hash == (AuditHash{}) {
		t.Fatalf("journal not sealed: %+v", stored)
	}
	listed, err := store.ListJournalEntries(ctx, 0, 10)
	if err != nil || len(listed) != 1 || !VerifyJournalChain(listed) {
		t.Fatalf("bad journal list len=%d err=%v", len(listed), err)
	}
	if _, err := store.ReverseJournalEntry(ctx, "store-journal-1", "store-journal-1-reversal", "void", "unit-test", nil); err != nil {
		t.Fatalf("reverse journal: %v", err)
	}
	if size, err := store.JournalSize(ctx); err != nil || size != 2 {
		t.Fatalf("journal size=%d err=%v", size, err)
	}

	ledgerEntry, err := store.AppendLedgerValue(ctx, NewFromMinor(123, USD), []byte("meta"))
	if err != nil {
		t.Fatalf("append ledger: %v", err)
	}
	if ledgerEntry.Seq != 1 {
		t.Fatalf("ledger seq=%d", ledgerEntry.Seq)
	}
	ok, err = store.VerifyLedger(ctx)
	if err != nil || !ok {
		t.Fatalf("verify ledger ok=%v err=%v", ok, err)
	}

	currencies, err := store.ListCurrencies(ctx)
	if err != nil || len(currencies) == 0 {
		t.Fatalf("currencies len=%d err=%v", len(currencies), err)
	}
	snap, err := store.CurrencySnapshot(ctx)
	if err != nil || !VerifyCurrencySnapshot(snap) {
		t.Fatalf("snapshot verify err=%v", err)
	}
}

func TestStoredWalletTotalInUsesStoreFXConverter(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	rate, err := NewFXRate(JPY, USD, 6667, 6, time.Now().UTC()) // 0.006667 USD/JPY
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetFXRate(ctx, rate); err != nil {
		t.Fatal(err)
	}
	wallet, err := NewStoredWallet("wallet-fx", store, store)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := wallet.ApplyMany(ctx, []Money{NewFromMinor(10000, USD), NewFromMinor(15000, JPY)}); err != nil {
		t.Fatal(err)
	}
	total, err := wallet.TotalIn(ctx, USD, HALF_UP)
	if err != nil {
		t.Fatal(err)
	}
	if total.Minor() != 20001 {
		t.Fatalf("total minor=%d want=20001", total.Minor())
	}
}

func TestMemoryWalletStoreContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	store := NewMemoryWalletStore()
	_, _, err := store.GetWalletBalance(ctx, "wallet", USD)
	if err == nil {
		t.Fatal("expected context cancellation error")
	}
}
