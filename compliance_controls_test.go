package money

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func TestComplianceMoneyRecordRoundTrip(t *testing.T) {
	m := NewFromMinor(-12345, MustCurrency("USD"))
	rec := NewMoneyRecord(m)
	got, err := rec.Money()
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equals(m) {
		t.Fatalf("round trip mismatch: got %v want %v", got, m)
	}
	rec.Scale = 3
	if _, err := rec.Money(); !errors.Is(err, ErrInvalidCurrency) {
		t.Fatalf("expected scale mismatch rejection, got %v", err)
	}
}

func TestComplianceJSONMinorConflictRejected(t *testing.T) {
	var m Money
	err := json.Unmarshal([]byte(`{"currency":"USD","amount":"1.00","minor":99,"scale":2}`), &m)
	if !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("expected minor/amount conflict, got %v", err)
	}
	err = json.Unmarshal([]byte(`{"currency":"USD","minor":100,"scale":2}`), &m)
	if err != nil {
		t.Fatalf("minor-only json should be accepted: %v", err)
	}
	if m.Minor() != 100 || m.Currency().Code != "USD" {
		t.Fatalf("unexpected money: %#v", m)
	}
}

func TestComplianceJournalIdempotencyReversalAndReconciliation(t *testing.T) {
	usd := MustCurrency("USD")
	ledger := NewJournalLedger()
	entry := JournalEntry{
		ID:             "txn-100",
		IdempotencyKey: "idem-100",
		ExternalRef:    "order-100",
		Timestamp:      time.Unix(100, 0).UTC(),
		EffectiveAt:    time.Unix(90, 0).UTC(),
		Description:    "settlement",
		CreatedBy:      "unit-test",
		Postings: []Posting{
			{AccountID: "cash", Side: Debit, Amount: NewFromMinor(2500, usd)},
			{AccountID: "revenue", Side: Credit, Amount: NewFromMinor(2500, usd)},
		},
		MetaHash: HashAuditFields(map[string]string{"source": "test"}),
	}
	first, err := ledger.AppendIdempotent(entry)
	if err != nil {
		t.Fatal(err)
	}
	second, err := ledger.AppendIdempotent(entry)
	if err != nil {
		t.Fatal(err)
	}
	if second.Hash != first.Hash || ledger.Size() != 1 {
		t.Fatal("idempotent retry should return original entry without appending")
	}
	entry.Postings[0].Amount = NewFromMinor(2600, usd)
	entry.Postings[1].Amount = NewFromMinor(2600, usd)
	if _, err := ledger.AppendIdempotent(entry); !errors.Is(err, ErrIdempotencyConflict) {
		t.Fatalf("expected idempotency conflict, got %v", err)
	}
	reversal, err := ledger.Reverse("txn-100", "txn-100-reversal", "void settlement", "unit-test", []byte("void"))
	if err != nil {
		t.Fatal(err)
	}
	if reversal.ReversesID != "txn-100" {
		t.Fatal("reversal should reference original entry")
	}
	if _, err := ledger.Reverse("txn-100", "txn-100-reversal-2", "duplicate void", "unit-test", nil); !errors.Is(err, ErrAlreadyReversed) {
		t.Fatalf("expected duplicate reversal rejection, got %v", err)
	}
	entries := ledger.Entries()
	if !VerifyJournalChain(entries) {
		t.Fatal("journal chain should verify")
	}
	report, err := ReconcileJournal(entries)
	if err != nil {
		t.Fatal(err)
	}
	if len(report) != 1 || !report[0].Balanced || !report[0].ChainVerified {
		t.Fatalf("unexpected reconciliation report: %#v", report)
	}
}

func TestComplianceFXQuoteAuditAndExpiry(t *testing.T) {
	usd := MustCurrency("USD")
	jpy := MustCurrency("JPY")
	ts := time.Unix(1000, 0).UTC()
	rate, err := NewFXRate(usd, jpy, 1500000, 4, ts)
	if err != nil {
		t.Fatal(err)
	}
	quote := FXQuote{Rate: rate, Provider: "bank", QuoteID: "q1", ReceivedAt: ts, ExpiresAt: ts.Add(time.Minute)}
	out, auditHash, err := ConvertFXWithQuote(New(100, usd), quote, ts.Add(time.Second), time.Hour, HALF_UP)
	if err != nil {
		t.Fatal(err)
	}
	if out.Minor() != 15000 || out.Currency().Code != "JPY" {
		t.Fatalf("bad fx conversion: %s", out.Canonical())
	}
	key := []byte("0123456789abcdef0123456789abcdef")
	sig, err := SignAuditHash(auditHash, key)
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyAuditHashSignature(auditHash, sig, key) {
		t.Fatal("audit signature should verify")
	}
	if _, _, err := ConvertFXWithQuote(New(100, usd), quote, ts.Add(2*time.Minute), time.Hour, HALF_UP); !errors.Is(err, ErrInvalidFXPath) {
		t.Fatalf("expected expired quote rejection, got %v", err)
	}
}

func TestComplianceRoundingCeilingFloorForNegativeRatios(t *testing.T) {
	usd := MustCurrency("USD")
	m := NewFromMinor(-1001, usd)
	ceil, err := m.MulRatio(1, 10, CEILING)
	if err != nil {
		t.Fatal(err)
	}
	floor, err := m.MulRatio(1, 10, FLOOR)
	if err != nil {
		t.Fatal(err)
	}
	if ceil.Minor() != -100 {
		t.Fatalf("ceiling should move toward +infinity, got %d", ceil.Minor())
	}
	if floor.Minor() != -101 {
		t.Fatalf("floor should move toward -infinity, got %d", floor.Minor())
	}
}

func TestComplianceCurrencySnapshotDeterministic(t *testing.T) {
	snap := NewCurrencySnapshot()
	if len(snap.Currencies) == 0 || !VerifyCurrencySnapshot(snap) {
		t.Fatalf("invalid currency snapshot: %#v", snap)
	}
	if len(AssessRuntimeControls()) == 0 {
		t.Fatal("runtime control assessment should return checks")
	}
}
