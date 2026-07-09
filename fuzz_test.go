package money

import "testing"

func FuzzParseCanonicalMoney(f *testing.F) {
	seeds := []string{"USD 0.00", "USD -1.23", "JPY 100", "NPR 999999.99", "BTC 0.00000001", "USD 1.999", "bad"}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		m, err := Parse(s)
		if err != nil {
			return
		}
		again, err := Parse(m.Canonical())
		if err != nil {
			t.Fatalf("canonical parse failed: %v", err)
		}
		if !again.Equals(m) {
			t.Fatalf("canonical round trip mismatch: %s vs %s", again.Canonical(), m.Canonical())
		}
	})
}

func FuzzProtoMoneyRoundTrip(f *testing.F) {
	f.Add(int64(0), "USD")
	f.Add(int64(100), "USD")
	f.Add(int64(-100), "USD")
	f.Add(int64(1), "JPY")
	f.Add(int64(1), "BTC")
	f.Fuzz(func(t *testing.T, minor int64, code string) {
		c, ok := GetCurrency(code)
		if !ok {
			return
		}
		m := NewFromMinor(minor, c)
		buf := m.MarshalProto()
		var got Money
		if err := got.UnmarshalProto(buf); err != nil {
			t.Fatalf("proto decode failed: %v", err)
		}
		if !got.Equals(m) {
			t.Fatalf("proto round trip mismatch: %s vs %s", got.Canonical(), m.Canonical())
		}
	})
}
