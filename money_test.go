package money

import (
	"testing"
)

// TestCurrencyOperations tests currency creation and management
func TestCurrencyOperations(t *testing.T) {
	tests := []struct {
		name     string
		code     string
		decimals int8
	}{
		{"USD", "USD", 2},
		{"EUR", "EUR", 2},
		{"JPY", "JPY", 0},
		{"BTC", "BTC", 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := RegisterCurrency(tt.code, tt.decimals)
			if c.Code != tt.code {
				t.Errorf("Code = %v, want %v", c.Code, tt.code)
			}
			if c.Decimals != tt.decimals {
				t.Errorf("Decimals = %v, want %v", c.Decimals, tt.decimals)
			}

			// Test retrieval
			retrieved, ok := GetCurrency(tt.code)
			if !ok {
				t.Errorf("Currency %s not found", tt.code)
			}
			if !retrieved.Equals(c) {
				t.Errorf("Retrieved currency doesn't match")
			}
		})
	}
}

// TestNew tests the New constructor
func TestNew(t *testing.T) {
	usd := RegisterCurrency("USD", 2)

	tests := []struct {
		name     string
		amount   int64
		expected int64 // minor units
	}{
		{"Zero", 0, 0},
		{"Positive", 100, 10000},
		{"Negative", -50, -5000},
		{"Large", 1000000, 100000000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(tt.amount, usd)
			if m.Minor() != tt.expected {
				t.Errorf("Minor() = %v, want %v", m.Minor(), tt.expected)
			}
		})
	}
}

// TestNewFromMinor tests direct minor unit construction
func TestNewFromMinor(t *testing.T) {
	usd := RegisterCurrency("USD", 2)

	tests := []struct {
		name  string
		minor int64
		major int64
		float float64
	}{
		{"Zero", 0, 0, 0.0},
		{"One dollar", 100, 1, 1.0},
		{"One cent", 1, 0, 0.01},
		{"Negative", -250, -2, -2.50},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewFromMinor(tt.minor, usd)
			if m.Minor() != tt.minor {
				t.Errorf("Minor() = %v, want %v", m.Minor(), tt.minor)
			}
			if m.Amount() != tt.major {
				t.Errorf("Amount() = %v, want %v", m.Amount(), tt.major)
			}
			if m.Float64() != tt.float {
				t.Errorf("Float64() = %v, want %v", m.Float64(), tt.float)
			}
		})
	}
}

// TestNewFromFloat tests floating point conversion with rounding
func TestNewFromFloat(t *testing.T) {
	usd := RegisterCurrency("USD", 2)

	tests := []struct {
		name     string
		amount   float64
		mode     RoundingMode
		expected int64 // minor units
	}{
		{"Simple", 100.50, HALF_UP, 10050},
		{"Round up half", 100.505, HALF_UP, 10051},
		{"Round down half", 100.504, HALF_DOWN, 10050},
		{"Negative", -50.25, HALF_UP, -5025},

		// Floating point precision edge cases
		{"Precision issue 1", 0.1 + 0.2, HALF_UP, 30},   // 0.1 + 0.2 = 0.30000000000000004
		{"Precision issue 2", 0.07 * 100, HALF_UP, 700}, // 0.07 * 100 = 7.00
		{"Precision issue 3", 1.005, HALF_UP, 100},      // 1.005 becomes 1.00499... in float

		// Large numbers
		{"Large positive", 999999999.99, HALF_UP, 99999999999},
		{"Large negative", -999999999.99, HALF_UP, -99999999999},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewFromFloat(tt.amount, usd, tt.mode)
			if m.Minor() != tt.expected {
				t.Errorf("Minor() = %v, want %v for %.20f", m.Minor(), tt.expected, tt.amount)
			}
		})
	}
}

// TestArithmeticOperations tests all arithmetic operations
func TestAdd(t *testing.T) {
	usd := RegisterCurrency("USD", 2)
	eur := RegisterCurrency("EUR", 2)

	tests := []struct {
		name    string
		a       Money
		b       Money
		want    int64
		wantErr bool
	}{
		{"Same currency", NewFromMinor(100, usd), NewFromMinor(50, usd), 150, false},
		{"Negative", NewFromMinor(100, usd), NewFromMinor(-50, usd), 50, false},
		{"Zero", NewFromMinor(100, usd), NewFromMinor(0, usd), 100, false},
		{"Different currency", NewFromMinor(100, usd), NewFromMinor(100, eur), 0, true},
		{"Overflow", NewFromMinor(maxInt64, usd), NewFromMinor(1, usd), 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.a.Add(tt.b)
			if (err != nil) != tt.wantErr {
				t.Errorf("Add() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.Minor() != tt.want {
				t.Errorf("Add() = %v, want %v", got.Minor(), tt.want)
			}
		})
	}
}

func TestSub(t *testing.T) {
	usd := RegisterCurrency("USD", 2)

	tests := []struct {
		name    string
		a       Money
		b       Money
		want    int64
		wantErr bool
	}{
		{"Simple", NewFromMinor(100, usd), NewFromMinor(50, usd), 50, false},
		{"Result negative", NewFromMinor(50, usd), NewFromMinor(100, usd), -50, false},
		{"Underflow", NewFromMinor(minInt64, usd), NewFromMinor(1, usd), 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.a.Sub(tt.b)
			if (err != nil) != tt.wantErr {
				t.Errorf("Sub() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.Minor() != tt.want {
				t.Errorf("Sub() = %v, want %v", got.Minor(), tt.want)
			}
		})
	}
}

func TestMul(t *testing.T) {
	usd := RegisterCurrency("USD", 2)

	tests := []struct {
		name    string
		money   Money
		factor  int64
		want    int64
		wantErr bool
	}{
		{"Simple", NewFromMinor(100, usd), 2, 200, false},
		{"By zero", NewFromMinor(100, usd), 0, 0, false},
		{"Negative", NewFromMinor(50, usd), -1, -50, false},
		{"Overflow", NewFromMinor(maxInt64, usd), 2, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.money.Mul(tt.factor)
			if (err != nil) != tt.wantErr {
				t.Errorf("Mul() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.Minor() != tt.want {
				t.Errorf("Mul() = %v, want %v", got.Minor(), tt.want)
			}
		})
	}
}

func TestDiv(t *testing.T) {
	usd := RegisterCurrency("USD", 2)

	tests := []struct {
		name    string
		money   Money
		divisor int64
		want    int64
		wantErr bool
	}{
		{"Simple", NewFromMinor(100, usd), 2, 50, false},
		{"Odd result", NewFromMinor(100, usd), 3, 33, false}, // Truncates
		{"By zero", NewFromMinor(100, usd), 0, 0, true},
		{"Negative", NewFromMinor(100, usd), -2, -50, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.money.Div(tt.divisor)
			if (err != nil) != tt.wantErr {
				t.Errorf("Div() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.Minor() != tt.want {
				t.Errorf("Div() = %v, want %v", got.Minor(), tt.want)
			}
		})
	}
}

func TestMulRatio(t *testing.T) {
	usd := RegisterCurrency("USD", 2)

	tests := []struct {
		name    string
		money   Money
		num     int64
		den     int64
		mode    RoundingMode
		want    int64
		wantErr bool
	}{
		{"Simple ratio", NewFromMinor(1000, usd), 1, 2, HALF_UP, 500, false},
		{"With rounding up", NewFromMinor(1000, usd), 1, 3, HALF_UP, 333, false},
		{"With rounding down", NewFromMinor(1000, usd), 1, 3, DOWN, 333, false},
		{"Zero denominator", NewFromMinor(1000, usd), 1, 0, HALF_UP, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.money.MulRatio(tt.num, tt.den, tt.mode)
			if (err != nil) != tt.wantErr {
				t.Errorf("MulRatio() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.Minor() != tt.want {
				t.Errorf("MulRatio() = %v, want %v", got.Minor(), tt.want)
			}
		})
	}
}

func TestPercent(t *testing.T) {
	usd := RegisterCurrency("USD", 2)

	tests := []struct {
		name    string
		money   Money
		percent float64
		mode    RoundingMode
		want    int64
	}{
		{"10 percent", NewFromMinor(10000, usd), 10, HALF_UP, 1000},
		{"7 percent", NewFromMinor(10000, usd), 7, HALF_UP, 700},
		{"0.5 percent", NewFromMinor(10000, usd), 0.5, HALF_UP, 50},
		{"Rounding case", NewFromMinor(10000, usd), 6.666, HALF_UP, 667},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.money.Percent(tt.percent, tt.mode)
			if got.Minor() != tt.want {
				t.Errorf("Percent() = %v, want %v", got.Minor(), tt.want)
			}
		})
	}
}

// TestComparison tests comparison operations
func TestCmp(t *testing.T) {
	usd := RegisterCurrency("USD", 2)
	eur := RegisterCurrency("EUR", 2)

	tests := []struct {
		name    string
		a       Money
		b       Money
		want    int
		wantErr bool
	}{
		{"Equal", NewFromMinor(100, usd), NewFromMinor(100, usd), 0, false},
		{"Less than", NewFromMinor(50, usd), NewFromMinor(100, usd), -1, false},
		{"Greater than", NewFromMinor(100, usd), NewFromMinor(50, usd), 1, false},
		{"Different currency", NewFromMinor(100, usd), NewFromMinor(100, eur), 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.a.Cmp(tt.b)
			if (err != nil) != tt.wantErr {
				t.Errorf("Cmp() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("Cmp() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestParse tests string parsing
func TestParse(t *testing.T) {
	RegisterCurrency("USD", 2)
	RegisterCurrency("EUR", 2)
	usd, _ := GetCurrency("USD")

	tests := []struct {
		name     string
		input    string
		currency []Currency
		want     int64
		wantErr  bool
	}{
		{"Currency first", "USD 100.50", nil, 10050, false},
		{"Amount first", "100.50 USD", nil, 10050, false},
		{"With currency param", "100.50", []Currency{usd}, 10050, false},
		{"Negative", "USD -50.25", nil, -5025, false},
		{"No currency", "100.50", nil, 0, true},
		{"Invalid format", "not a number", nil, 0, true},
		{"Zero", "USD 0.00", nil, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input, tt.currency...)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.Minor() != tt.want {
				t.Errorf("Parse() = %v, want %v", got.Minor(), tt.want)
			}
		})
	}
}

// TestParseAny tests parsing multiple types
func TestParseAny(t *testing.T) {
	usd := RegisterCurrency("USD", 2)

	tests := []struct {
		name     string
		value    any
		currency []Currency
		want     int64
		wantErr  bool
	}{
		{"String with currency", "USD 100.50", nil, 10050, false},
		{"String with param", "100.50", []Currency{usd}, 10050, false},
		{"Float64", float64(100.50), []Currency{usd}, 10050, false},
		{"Int64 as minor", int64(10050), []Currency{usd}, 10050, false},
		{"Int", int(100), []Currency{usd}, 100, false},
		{"Float32", float32(50.25), []Currency{usd}, 5025, false},
		{"No currency for number", float64(100.50), nil, 0, true},
		{"Invalid type", true, []Currency{usd}, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAny(tt.value, tt.currency...)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseAny() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got.Minor() != tt.want {
				t.Errorf("ParseAny() = %v, want %v", got.Minor(), tt.want)
			}
		})
	}
}

// TestZero tests the Zero function
func TestZero(t *testing.T) {
	usd := RegisterCurrency("USD", 2)

	z := Zero(usd)
	if !z.IsZero() {
		t.Errorf("Zero() should return zero money")
	}
	if z.Minor() != 0 {
		t.Errorf("Zero() Minor() = %v, want 0", z.Minor())
	}
	if !z.Currency().Equals(usd) {
		t.Errorf("Zero() currency doesn't match")
	}
}

// TestWithCurrency tests currency change
func TestWithCurrency(t *testing.T) {
	usd := RegisterCurrency("USD", 2)
	eur := RegisterCurrency("EUR", 2)

	m := NewFromMinor(10050, usd)
	changed := m.WithCurrency(eur)

	if changed.Minor() != m.Minor() {
		t.Errorf("WithCurrency() changed minor units: got %v, want %v", changed.Minor(), m.Minor())
	}
	if !changed.Currency().Equals(eur) {
		t.Errorf("WithCurrency() currency not changed")
	}
	if changed.Currency().Equals(usd) {
		t.Errorf("WithCurrency() still has old currency")
	}
}

// TestMoneyProperties tests immutability and properties
func TestMoneyProperties(t *testing.T) {
	usd := RegisterCurrency("USD", 2)

	tests := []struct {
		name       string
		money      Money
		isZero     bool
		isPositive bool
		isNegative bool
	}{
		{"Zero", NewFromMinor(0, usd), true, false, false},
		{"Positive", NewFromMinor(100, usd), false, true, false},
		{"Negative", NewFromMinor(-100, usd), false, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.money.IsZero() != tt.isZero {
				t.Errorf("IsZero() = %v, want %v", tt.money.IsZero(), tt.isZero)
			}
			if tt.money.IsPositive() != tt.isPositive {
				t.Errorf("IsPositive() = %v, want %v", tt.money.IsPositive(), tt.isPositive)
			}
			if tt.money.IsNegative() != tt.isNegative {
				t.Errorf("IsNegative() = %v, want %v", tt.money.IsNegative(), tt.isNegative)
			}
		})
	}
}

func TestAbs(t *testing.T) {
	usd := RegisterCurrency("USD", 2)

	tests := []struct {
		name  string
		money Money
		want  int64
	}{
		{"Positive", NewFromMinor(100, usd), 100},
		{"Negative", NewFromMinor(-100, usd), 100},
		{"Zero", NewFromMinor(0, usd), 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.money.Abs()
			if got.Minor() != tt.want {
				t.Errorf("Abs() = %v, want %v", got.Minor(), tt.want)
			}
		})
	}
}

func TestNeg(t *testing.T) {
	usd := RegisterCurrency("USD", 2)

	tests := []struct {
		name  string
		money Money
		want  int64
	}{
		{"Positive", NewFromMinor(100, usd), -100},
		{"Negative", NewFromMinor(-100, usd), 100},
		{"Zero", NewFromMinor(0, usd), 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.money.Neg()
			if got.Minor() != tt.want {
				t.Errorf("Neg() = %v, want %v", got.Minor(), tt.want)
			}
		})
	}
}

// TestFloatingPointPrecision specifically tests floating point edge cases
func TestFloatingPointPrecision(t *testing.T) {
	usd := RegisterCurrency("USD", 2)

	// These are notorious floating point precision issues
	tests := []struct {
		name      string
		operation func() Money
		want      int64
	}{
		{
			"0.1 + 0.2",
			func() Money {
				return NewFromFloat(0.1+0.2, usd, HALF_UP)
			},
			30,
		},
		{
			"0.07 * 100",
			func() Money {
				return NewFromFloat(0.07*100, usd, HALF_UP)
			},
			700,
		},
		{
			"Multiple adds",
			func() Money {
				m := NewFromFloat(0.1, usd)
				m, _ = m.Add(NewFromFloat(0.1, usd))
				m, _ = m.Add(NewFromFloat(0.1, usd))
				return m
			},
			30,
		},
		{
			"Division and multiply",
			func() Money {
				m := NewFromMinor(100, usd)
				m, _ = m.Div(3)
				m, _ = m.Mul(3)
				return m
			},
			99, // Loses precision due to integer division
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.operation()
			if got.Minor() != tt.want {
				t.Errorf("Operation = %v, want %v", got.Minor(), tt.want)
			}
		})
	}
}

// TestCurrencyWithDifferentDecimals tests currencies with different decimal places
func TestCurrencyWithDifferentDecimals(t *testing.T) {
	usd := RegisterCurrency("USD", 2) // 2 decimals
	jpy := RegisterCurrency("JPY", 0) // No decimals
	btc := RegisterCurrency("BTC", 8) // 8 decimals

	tests := []struct {
		name     string
		amount   float64
		currency Currency
		want     int64
	}{
		{"USD 100.50", 100.50, usd, 10050},
		{"JPY 1000", 1000.0, jpy, 1000},
		{"BTC 0.00000001", 0.00000001, btc, 1},
		{"BTC 1.23456789", 1.23456789, btc, 123456789},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewFromFloat(tt.amount, tt.currency, HALF_UP)
			if m.Minor() != tt.want {
				t.Errorf("Minor() = %v, want %v", m.Minor(), tt.want)
			}
		})
	}
}

// TestImmutability ensures operations don't mutate original Money
func TestImmutability(t *testing.T) {
	usd := RegisterCurrency("USD", 2)
	original := NewFromMinor(100, usd)
	originalMinor := original.Minor()

	// Perform various operations
	original.Add(NewFromMinor(50, usd))
	original.Sub(NewFromMinor(25, usd))
	original.Mul(2)
	original.Div(2)
	original.Abs()
	original.Neg()
	original.WithCurrency(usd)

	// Original should be unchanged
	if original.Minor() != originalMinor {
		t.Errorf("Money was mutated: got %v, want %v", original.Minor(), originalMinor)
	}
}

// TestAllRoundingModes tests all rounding modes comprehensively
func TestAllRoundingModes(t *testing.T) {
	usd := RegisterCurrency("USD", 2)

	tests := []struct {
		name   string
		amount float64
		mode   RoundingMode
		want   int64
	}{
		{"HALF_UP positive", 100.505, HALF_UP, 10051},
		{"HALF_UP negative", -100.505, HALF_UP, -10051},
		{"HALF_DOWN positive", 100.505, HALF_DOWN, 10051},   // 100.505 rounds up at exactly .5
		{"HALF_DOWN negative", -100.505, HALF_DOWN, -10051}, // Same for negative
		{"HALF_EVEN even", 100.505, HALF_EVEN, 10050},       // Round to even
		{"HALF_EVEN odd", 100.515, HALF_EVEN, 10052},        // Round to even
		{"UP positive", 100.501, UP, 10051},
		{"UP negative", -100.501, UP, -10050},
		{"DOWN positive", 100.509, DOWN, 10050},
		{"DOWN negative", -100.509, DOWN, -10051},
		{"TRUNC positive", 100.999, TRUNC, 10099},
		{"TRUNC negative", -100.999, TRUNC, -10099},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewFromFloat(tt.amount, usd, tt.mode)
			if m.Minor() != tt.want {
				t.Errorf("Minor() = %v, want %v", m.Minor(), tt.want)
			}
		})
	}
}
