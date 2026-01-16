package money

import (
	"strings"
	"testing"
	"time"
)

func TestEnhancedMoney(t *testing.T) {

	// Test currency lookup
	usd, ok := GetCurrency("USD")
	if !ok {
		t.Fatal("USD currency not found")
	}

	if usd.Symbol != "$" {
		t.Errorf("Expected USD symbol $, got %s", usd.Symbol)
	}

	// Test money creation and immutability
	m1 := NewFromMinor(12345, usd) // $123.45
	m2 := m1.Abs()                 // Should return new instance

	if &m1 == &m2 {
		t.Error("Money operations should return new instances")
	}

	// Test arithmetic with overflow detection
	large := NewFromMinor(9223372036854775800, usd)
	_, err := large.Add(NewFromMinor(100, usd))
	if err != ErrOverflow {
		t.Error("Expected overflow error")
	}

	// Test percentage operations
	result := m1.Percent(10, HALF_UP)   // 10% of $123.45
	expected := NewFromMinor(1235, usd) // $12.35 (rounded up)
	if !result.Equals(expected) {
		t.Errorf("Expected %v, got %v", expected, result)
	}

	// Test ratio operations
	ratio, err := m1.MulRatio(3, 4, HALF_UP) // 3/4 of $123.45
	if err != nil {
		t.Fatal(err)
	}
	expectedRatio := NewFromMinor(9259, usd) // $92.59
	if !ratio.Equals(expectedRatio) {
		t.Errorf("Expected %v, got %v", expectedRatio, ratio)
	}

	// Test formatting
	formatted := m1.Format(WithLocale(LocaleEnUS))
	// Diagnostic: always log bytes to debug intermittent mismatch
	// Use explicit country-prefixed parsing for round-trip verification (avoid ambiguous "$")
	parsedBack, err := ParseMoney(usd.Code[:2] + usd.Symbol + strings.TrimPrefix(formatted, usd.Symbol))
	if err != nil {
		t.Fatalf("Formatted value %q did not parse with explicit prefix: %v", formatted, err)
	}
	if !parsedBack.Equals(m1) {
		t.Fatalf("Format/Parse roundtrip failed: formatted=%q parsed=%v", formatted, parsedBack)
	}

	// Test custom formatting
	opts := FormatOptions{
		ShowSymbol:    true,
		UseAccounting: true,
		GroupSep:      ",",
		DecimalSep:    ".",
		SymbolFirst:   true,
	}

	negative := NewFromMinor(-123456, usd)
	negFormatted := negative.FormatWith(opts)
	if negFormatted != "($1,234.56)" {
		t.Errorf("Expected ($1,234.56), got %s", negFormatted)
	}

	// Test parsing with explicit symbol+code prefix
	parsed, err := ParseMoney("US$123.45")
	if err != nil {
		t.Fatal(err)
	}
	if !parsed.Equals(m1) {
		t.Errorf("Expected %v, got %v", m1, parsed)
		t.Logf("m1: amount=%d currency=%+v", m1.Minor(), m1.Currency())
		t.Logf("parsed: amount=%d currency=%+v", parsed.Minor(), parsed.Currency())
	}

	// Test FX conversion
	eur, _ := GetCurrency("EUR")
	fxStore := NewFXRateStore()

	rate := FXRate{
		From:      usd,
		To:        eur,
		Rate:      85000, // 0.85 EUR per USD
		Precision: 5,
		Timestamp: time.Now(),
	}
	fxStore.SetRate(rate)

	converted, err := fxStore.ConvertFXAt(m1, eur, time.Now(), HALF_UP)
	if err != nil {
		t.Fatal(err)
	}

	// Should be approximately €104.93
	if converted.currency != eur {
		t.Error("Currency should be EUR after conversion")
	}

	// Test tax calculations
	tax := Tax{
		Name:     "VAT",
		Rate:     2000, // 20%
		Type:     TaxExclusive,
		Rounding: HALF_UP,
	}

	taxResult, err := m1.ApplyTax(tax)
	if err != nil {
		t.Fatal(err)
	}

	expectedTax := NewFromMinor(2469, usd) // $24.69
	if !taxResult.Tax.Equals(expectedTax) {
		t.Errorf("Expected tax %v, got %v", expectedTax, taxResult.Tax)
	}

	// Test wallet operations
	wallet := NewWallet(fxStore)

	err = wallet.Add(m1)
	if err != nil {
		t.Fatal(err)
	}

	balance := wallet.Balance(usd)
	if !balance.Equals(m1) {
		t.Errorf("Expected balance %v, got %v", m1, balance)
	}

	// Test aggregations
	amounts := []Money{
		NewFromMinor(1000, usd),
		NewFromMinor(2000, usd),
		NewFromMinor(3000, usd),
	}

	sum, err := Sum(amounts)
	if err != nil {
		t.Fatal(err)
	}

	expectedSum := NewFromMinor(6000, usd)
	if !sum.Equals(expectedSum) {
		t.Errorf("Expected sum %v, got %v", expectedSum, sum)
	}

	avg, err := Average(amounts, HALF_UP)
	if err != nil {
		t.Fatal(err)
	}

	expectedAvg := NewFromMinor(2000, usd)
	if !avg.Equals(expectedAvg) {
		t.Errorf("Expected average %v, got %v", expectedAvg, avg)
	}

	// Test allocation
	allocated, err := m1.Allocate([]int64{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}

	if len(allocated) != 3 {
		t.Error("Expected 3 allocated amounts")
	}

	// Verify allocation sums to original
	allocSum, err := Sum(allocated)
	if err != nil {
		t.Fatal(err)
	}

	if !allocSum.Equals(m1) {
		t.Errorf("Allocation sum %v should equal original %v", allocSum, m1)
	}
}

func TestRoundingModes(t *testing.T) {
	usd := MustCurrency("USD")

	// Test different rounding modes
	testCases := []struct {
		amount   int64
		percent  float64
		mode     RoundingMode
		expected int64
	}{
		{1000, 33.333, HALF_UP, 333},   // 33.333% of $10.00 = $3.33 (rounded up)
		{1000, 33.333, HALF_DOWN, 333}, // 33.333% of $10.00 = $3.33 (rounded down)
		{1000, 33.333, HALF_EVEN, 333}, // 33.333% of $10.00 = $3.33 (banker's)
		{1000, 33.333, UP, 334},        // 33.333% of $10.00 = $3.34 (ceiling)
		{1000, 33.333, DOWN, 333},      // 33.333% of $10.00 = $3.33 (floor)
		{1000, 33.333, TRUNC, 333},     // 33.333% of $10.00 = $3.33 (truncate)
	}

	for _, tc := range testCases {
		m := NewFromMinor(tc.amount, usd)
		result := m.Percent(tc.percent, tc.mode)

		if result.amount != tc.expected {
			t.Errorf("Amount %d, percent %.3f, mode %d: expected %d, got %d",
				tc.amount, tc.percent, tc.mode, tc.expected, result.amount)
		}
	}
}

func BenchmarkEnhancedOperations(b *testing.B) {
	usd := MustCurrency("USD")
	m1 := NewFromMinor(12345, usd)

	b.Run("Percent", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = m1.Percent(10.5, HALF_UP)
		}
	})

	b.Run("Format", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_ = m1.Format(WithLocale(LocaleEnUS))
		}
	})

	b.Run("ParseSymbol", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			_, _ = ParseMoney("US$123.45")
		}
	})
}
