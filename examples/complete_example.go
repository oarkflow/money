//go:build ignore

package main

import (
	"context"
	"fmt"
	"time"

	"github.com/oarkflow/money"
)

func main() {
	// =============================================================================
	// 1. Currency setup — freeze registry after startup
	// =============================================================================
	money.FreezeCurrencyRegistry()
	fmt.Println("Registry frozen:", money.CurrencyRegistryFrozen())

	snap := money.NewCurrencySnapshot()
	fmt.Println("Currency snapshot hash:", snap.Hash.Hex()[:16]+"...")
	fmt.Println("Snapshot verifiable:", money.VerifyCurrencySnapshot(snap))

	usd, eur := money.USD, money.EUR

	// =============================================================================
	// 2. Money creation — multiple constructors
	// =============================================================================
	price := money.NewFromMinor(4999, usd) // $49.99
	qty := int64(3)

	total, _ := price.Mul(qty) // $149.97
	fmt.Printf("\nLine total: %s\n", total.Format())

	parsed, _ := money.Parse("EUR 89.95")
	fmt.Printf("Parsed EUR: %s\n", parsed.Format())

	record := money.NewMoneyRecord(total)
	fmt.Printf("MoneyRecord: %+v\n", record)
	roundTrip, _ := record.Money()
	fmt.Println("Record round-trip equals total:", roundTrip.Equals(total))

	// =============================================================================
	// 3. Arithmetic — percentages, ratios, split
	// =============================================================================
	discount, _ := total.PercentBPS(1000, money.HALF_UP) // 10% discount = $15.00
	afterDiscount, _ := total.Sub(discount)
	fmt.Printf("\nAfter 10%% discount: %s\n", afterDiscount.Format())

	taxResult, _ := afterDiscount.ApplyTax(money.Tax{
		Name: "VAT", Rate: 2000, Type: money.TaxExclusive, Rounding: money.HALF_UP,
	})
	fmt.Printf("Tax: %s, Grand total: %s\n", taxResult.Tax.Format(), taxResult.Total.Format())

	splitAmounts, _ := taxResult.Total.Split(3)
	fmt.Println("Split 3 ways:")
	for i, s := range splitAmounts {
		fmt.Printf("  Part %d: %s\n", i+1, s.Format())
	}

	allocated, _ := taxResult.Total.Allocate([]int64{50, 30, 20})
	fmt.Println("Allocate 50/30/20:")
	for i, s := range allocated {
		fmt.Printf("  Share %d: %s\n", i+1, s.Format())
	}

	// =============================================================================
	// 4. FX conversion — auditable quotes
	// =============================================================================
	rate, _ := money.NewFXRate(usd, eur, 9200, 4, time.Now()) // 0.9200 EUR/USD
	fmt.Printf("\nFX rate: 1 %s = %s\n", usd.Code, formatRate(rate))

	converted, _ := money.ConvertFX(taxResult.Total, rate, money.HALF_UP)
	fmt.Printf("Converted to EUR: %s\n", converted.Format())

	quote := money.FXQuote{
		Rate: rate, Provider: "AcmeFX", QuoteID: "q-42",
		ReceivedAt: time.Now(), ExpiresAt: time.Now().Add(30 * time.Second),
	}
	convertedWithQuote, auditHash, _ := money.ConvertFXWithQuote(
		taxResult.Total, quote, time.Now(), 30*time.Second, money.HALF_UP,
	)
	fmt.Printf("Quoted conversion: %s (audit: %x...)\n", convertedWithQuote.Format(), auditHash[:6])

	// =============================================================================
	// 5. Store-backed wallet — idempotent, atomic mutations
	// =============================================================================
	ctx := context.Background()
	store := money.NewMemoryStore()
	fxStore := money.NewFXRateStore()
	fxStore.SetRate(rate)

	wallet, _ := money.NewStoredWallet("customer-123", store, fxStore)

	wallet.Add(ctx, taxResult.Total,
		money.WithWalletIdempotencyKey("pay-001"),
		money.WithWalletReason("order payment"),
		money.WithWalletActor("svc-checkout"),
	)
	fmt.Printf("\nWallet USD balance: %s\n", mustBalance(wallet, ctx, usd))

	// Second call with same idempotency key is a no-op
	err := wallet.Add(ctx, taxResult.Total,
		money.WithWalletIdempotencyKey("pay-001"),
	)
	fmt.Printf("Idempotent re-apply error: %v\n", err)

	wallet.Add(ctx, convertedWithQuote,
		money.WithWalletIdempotencyKey("pay-001-eur"),
		money.WithWalletReason("eur deposit"),
		money.WithWalletActor("svc-fx"),
	)
	fmt.Printf("Wallet EUR balance: %s\n", mustBalance(wallet, ctx, eur))

	totalInEUR, _ := wallet.TotalIn(ctx, eur, money.HALF_UP)
	fmt.Printf("Wallet total in EUR: %s\n", totalInEUR.Format())

	// =============================================================================
	// 6. Double-entry journal — postings, reversal, trial balance
	// =============================================================================
	ledger := money.NewJournalLedger()

	entry1, _ := ledger.Append(money.JournalEntry{
		ID: "txn-001", Timestamp: time.Now().UTC(),
		Description: "customer order", CreatedBy: "svc-checkout",
		Postings: []money.Posting{
			{AccountID: "cash", Side: money.Debit, Amount: taxResult.Total},
			{AccountID: "revenue", Side: money.Credit, Amount: taxResult.Total},
		},
	})
	fmt.Printf("\nJournal entry seq=%d hash=%x...\n", entry1.Seq, entry1.Hash[:6])

	entry2, _ := ledger.Append(money.JournalEntry{
		ID: "txn-002", Timestamp: time.Now().UTC(),
		Description: "fx conversion fee", CreatedBy: "svc-fx",
		Postings: []money.Posting{
			{AccountID: "fee-income", Side: money.Credit, Amount: money.NewFromMinor(150, usd)},
			{AccountID: "cash", Side: money.Debit, Amount: money.NewFromMinor(150, usd)},
		},
	})
	fmt.Printf("Second entry seq=%d hash=%x...\n", entry2.Seq, entry2.Hash[:6])

	chainOK := money.VerifyJournalChain(ledger.Entries())
	fmt.Println("Chain valid:", chainOK)

	reversal, _ := ledger.Reverse("txn-002", "txn-002-rev",
		"void fx fee", "svc-audit", []byte("duplicate charge"),
	)
	fmt.Printf("Reversal seq=%d reverses=%s hash=%x...\n", reversal.Seq, reversal.ReversesID, reversal.Hash[:6])

	chainOK = money.VerifyJournalChain(ledger.Entries())
	fmt.Println("Chain after reversal:", chainOK)

	recon, _ := money.ReconcileJournal(ledger.Entries())
	for _, r := range recon {
		fmt.Printf("Recon %s: balanced=%v debits=%s credits=%s\n",
			r.Currency.Code, r.Balanced,
			r.DebitTotal.Format(), r.CreditTotal.Format())
	}

	// =============================================================================
	// 7. Compliance controls — runtime assessment
	// =============================================================================
	checks := money.AssessRuntimeControls()
	fmt.Println("\nRuntime controls:")
	for _, c := range checks {
		status := "PASS"
		if !c.Passed {
			status = "FAIL"
		}
		fmt.Printf("  [%s] %s: %s\n", status, c.Name, c.Detail)
	}

	// Audit hash example
	meta := money.HashAuditFields(map[string]string{
		"actor": "svc-checkout", "request_id": "req-abc", "reason": "purchase",
	})
	fmt.Printf("\nAudit meta hash: %x...\n", meta[:6])

	// =============================================================================
	// 8. Serialization round-trips
	// =============================================================================
	fmt.Println("\nSerialization:")
	fmt.Println("  Canonical:", taxResult.Total.Canonical())
	jsonBytes, _ := taxResult.Total.MarshalJSON()
	fmt.Println("  JSON:", string(jsonBytes))
	protoBytes := taxResult.Total.MarshalProto()
	fmt.Printf("  Protobuf: %d bytes\n", len(protoBytes))
	fbBytes, _ := taxResult.Total.MarshalFlatBuffer()
	fmt.Printf("  FlatBuffer: %d bytes\n", len(fbBytes))

	fmt.Println("\nDone — all systems operational.")
}

func formatRate(r money.FXRate) string {
	return fmt.Sprintf("%s (rate %d / 10^%d)", r.To.Code, r.Rate, r.Precision)
}

func mustBalance(w *money.StoredWallet, ctx context.Context, c money.Currency) string {
	b, err := w.Balance(ctx, c)
	if err != nil {
		return fmt.Sprintf("error: %v", err)
	}
	return b.Format()
}
