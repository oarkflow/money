package money

import (
	"database/sql/driver"
	"errors"
	"testing"
	"time"
)

func TestProductionFXScaleNormalization(t *testing.T) {
	usd := MustCurrency("USD")
	jpy := MustCurrency("JPY")
	m := New(100, usd)                                       // USD 100.00
	rate, err := NewFXRate(usd, jpy, 1500000, 4, time.Now()) // 150.0000 JPY/USD
	if err != nil {
		t.Fatal(err)
	}
	got, err := ConvertFX(m, rate, HALF_UP)
	if err != nil {
		t.Fatal(err)
	}
	if got.Minor() != 15000 || !sameCurrency(got.Currency(), jpy) {
		t.Fatalf("USD 100 at 150.0000 should be JPY 15000 minor units, got %s minor=%d", got.Canonical(), got.Minor())
	}
}

func TestProductionSQLCanonicalRoundTrip(t *testing.T) {
	usd := MustCurrency("USD")
	original := NewFromMinor(10050, usd)
	v, err := original.Value()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := v.(driver.Value); !ok {
		t.Fatal("Value must satisfy driver.Value")
	}
	if v != "USD 100.50" {
		t.Fatalf("expected canonical SQL value, got %#v", v)
	}
	var scanned Money
	if err := scanned.Scan(v); err != nil {
		t.Fatal(err)
	}
	if !scanned.Equals(original) {
		t.Fatalf("roundtrip mismatch: %s vs %s", scanned.Canonical(), original.Canonical())
	}
}

func TestProductionStrictParseRejectsPrecisionLoss(t *testing.T) {
	if _, err := Parse("USD 1.999"); !errors.Is(err, ErrInvalidFormat) {
		t.Fatalf("expected strict precision rejection, got %v", err)
	}
	jpy := MustCurrency("JPY")
	if _, err := Parse("1.1", jpy); !errors.Is(err, ErrInvalidFormat) {
		t.Fatalf("expected zero-decimal fraction rejection, got %v", err)
	}
}

func TestProductionNegativeFormattingAndSplit(t *testing.T) {
	usd := MustCurrency("USD")
	m := NewFromMinor(-50, usd)
	if got := m.Canonical(); got != "USD -0.50" {
		t.Fatalf("canonical negative cents mismatch: %q", got)
	}
	parts, err := NewFromMinor(-5, usd).Split(2)
	if err != nil {
		t.Fatal(err)
	}
	sum, err := Sum(parts)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Minor() != -5 {
		t.Fatalf("negative split must preserve total, got %d", sum.Minor())
	}
}

func TestProductionWalletTotalRequiresFX(t *testing.T) {
	w := NewWallet(nil)
	if err := w.Add(New(100, MustCurrency("USD"))); err != nil {
		t.Fatal(err)
	}
	if _, err := w.TotalIn(MustCurrency("EUR"), HALF_UP); !errors.Is(err, ErrInvalidFXPath) {
		t.Fatalf("expected missing FX error, got %v", err)
	}
}

func TestProductionJournalLedgerBalancedAndTamperEvident(t *testing.T) {
	usd := MustCurrency("USD")
	ledger := NewJournalLedger()
	entry, err := ledger.Append(JournalEntry{
		ID:          "txn-1",
		Timestamp:   time.Unix(1, 0).UTC(),
		Description: "cash sale",
		Postings: []Posting{
			{AccountID: "cash", Side: Debit, Amount: NewFromMinor(10000, usd)},
			{AccountID: "revenue", Side: Credit, Amount: NewFromMinor(10000, usd)},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyJournalChain([]JournalEntry{entry}) {
		t.Fatal("journal chain should verify")
	}
	entry.Postings[0].Amount = NewFromMinor(9999, usd)
	if VerifyJournalChain([]JournalEntry{entry}) {
		t.Fatal("tampered journal chain should not verify")
	}
}

func TestProductionCheckedConstructorsAndCurrencyValidation(t *testing.T) {
	usd := MustCurrency("USD")
	if _, err := NewChecked(maxInt64, usd); !errors.Is(err, ErrOverflow) {
		t.Fatalf("expected constructor overflow, got %v", err)
	}
	if _, err := RegisterCurrencyStrict("US\"D", 2); !errors.Is(err, ErrInvalidCurrency) {
		t.Fatalf("expected invalid currency rejection, got %v", err)
	}
}
