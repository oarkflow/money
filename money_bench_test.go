package money

import "testing"

var (
	benchUSD   = RegisterCurrency("USD", 2)
	benchJPY   = RegisterCurrency("JPY", 0)
	benchNet   = NewFromMinor(12_345_678, benchUSD)
	benchOther = NewFromMinor(98_765_432, benchUSD)
	benchRate  = FXRate{From: benchUSD, To: benchJPY, Rate: 1332450, Precision: 4}
)

func BenchmarkAdd(b *testing.B) {
	b.ReportAllocs()
	var sink Money
	for i := 0; i < b.N; i++ {
		v, err := benchNet.Add(benchOther)
		if err != nil {
			b.Fatal(err)
		}
		sink = v
	}
	_ = sink
}

func BenchmarkConvertFX(b *testing.B) {
	b.ReportAllocs()
	var sink Money
	for i := 0; i < b.N; i++ {
		v, err := ConvertFX(benchNet, benchRate, HALF_UP)
		if err != nil {
			b.Fatal(err)
		}
		sink = v
	}
	_ = sink
}

func BenchmarkPercent(b *testing.B) {
	b.ReportAllocs()
	var sink Money
	for i := 0; i < b.N; i++ {
		sink = benchNet.Percent(12.5, HALF_UP)
	}
	_ = sink
}

func BenchmarkLedgerAppend(b *testing.B) {
	b.ReportAllocs()
	led := NewLedger()
	meta := []byte("benchmark")
	metaHash := hashBytes(meta)
	for i := 0; i < b.N; i++ {
		next, _ := led.AppendHashed(benchNet, metaHash)
		led = next
	}
}

func BenchmarkFormat(b *testing.B) {
	b.ReportAllocs()
	var sink string
	for i := 0; i < b.N; i++ {
		sink = benchNet.Format(WithLocale(LocaleEnUS))
	}
	_ = sink
}
