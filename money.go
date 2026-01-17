package money

import (
	"bytes"
	"database/sql/driver"
	"encoding"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
)

// Money represents an immutable monetary value following Fowler's Money pattern.
// Amount is stored as the smallest unit (e.g., cents) to avoid floating point issues.
// All operations return new instances to prevent accidental mutation.
type Money struct {
	amount   int64
	currency Currency
}

// Currency represents a currency with its metadata
type Currency struct {
	Code     string
	Decimals int8
	Symbol   string
	Name     string
}

// String returns the currency code
func (c Currency) String() string {
	return c.Code
}

// Equals checks if two currencies are the same
func (c Currency) Equals(other Currency) bool {
	return c.Code == other.Code
}

// New creates a Money instance with the specified amount in major units (e.g., dollars)
func (c Currency) New(amount int64) Money {
	return New(amount, c)
}

// NewFromMinor creates a Money instance with the specified amount in minor units (e.g., cents)
func (c Currency) NewFromMinor(amount int64) Money {
	return NewFromMinor(amount, c)
}

// NewFromFloat creates a Money instance from a floating-point value
// Optional rounding mode defaults to HALF_UP if not provided
func (c Currency) NewFromFloat(amount float64, round ...RoundingMode) Money {
	return NewFromFloat(amount, c, round...)
}

// Zero returns a zero Money value for this currency
func (c Currency) Zero() Money {
	return NewFromMinor(0, c)
}

// IsValid checks if the currency has been properly initialized
func (c Currency) IsValid() bool {
	return c.Code != ""
}

var (
	ErrCurrencyMismatch = errors.New("currency mismatch")
	ErrDivisionByZero   = errors.New("division by zero")
	ErrInvalidAmount    = errors.New("invalid amount")
	ErrOverflow         = errors.New("arithmetic overflow")
	ErrInvalidCurrency  = errors.New("invalid currency")
	ErrInvalidFormat    = errors.New("invalid format")
	ErrTooManyTaxSteps  = errors.New("too many tax steps")
	ErrInvalidFXPath    = errors.New("invalid fx path")
	ErrCorruptProto     = errors.New("protobuf payload corrupt")
	ErrCorruptFlatbuf   = errors.New("flatbuffer payload corrupt")
	ErrSmallBuffer      = errors.New("buffer too small")
)

const (
	maxInt64 = 1<<63 - 1
	minInt64 = -1 << 63
)

var (
	registryMu sync.RWMutex
	registry   = map[string]Currency{}
)

func RegisterCurrency(code string, decimals int8) Currency {
	c := newCurrency(code, decimals, "", "")
	registryMu.Lock()
	registry[c.Code] = c
	registryMu.Unlock()
	return c
}

func RegisterCurrencyFull(code, symbol, name string, decimals int8) Currency {
	c := newCurrency(code, decimals, symbol, name)
	registryMu.Lock()
	registry[c.Code] = c
	registryMu.Unlock()
	return c
}

func newCurrency(code string, decimals int8, symbol, name string) Currency {
	return Currency{
		Code:     strings.ToUpper(code),
		Decimals: decimals,
		Symbol:   symbol,
		Name:     name,
	}
}

func GetCurrency(code string) (Currency, bool) {
	registryMu.RLock()
	c, ok := registry[strings.ToUpper(code)]
	registryMu.RUnlock()
	return c, ok
}

func MustCurrency(code string) Currency {
	if c, ok := GetCurrency(code); ok {
		return c
	}
	panic("currency not registered: " + code)
}

// Accessors

func (m Money) Minor() int64       { return m.amount }
func (m Money) Amount() int64      { return m.amount / pow10(m.currency.Decimals) }
func (m Money) Float64() float64 {
	return float64(m.amount) / float64(pow10(m.currency.Decimals))
}
func (m Money) Currency() Currency { return m.currency }
func (m Money) IsZero() bool       { return m.amount == 0 }
func (m Money) IsPositive() bool   { return m.amount > 0 }
func (m Money) IsNegative() bool   { return m.amount < 0 }
func (m Money) Abs() Money {
	if m.amount < 0 {
		return Money{-m.amount, m.currency}
	}
	return m
}
func (m Money) Neg() Money          { return Money{-m.amount, m.currency} }
func (m Money) Equals(o Money) bool { return m.amount == o.amount && m.currency == o.currency }

// WithCurrency returns a new Money with a different currency.
// The numeric value (minor units) remains the same.
// This is useful when you need to reinterpret the same numeric value as a different currency.
// Example: $100.50 (10050 cents) → €100.50 (10050 cents)
func (m Money) WithCurrency(currency Currency) Money {
	return Money{amount: m.amount, currency: currency}
}

// Arithmetic

func (m Money) Add(o Money) (Money, error) {
	if m.currency != o.currency {
		return Money{}, ErrCurrencyMismatch
	}
	if overflowAdd(m.amount, o.amount) {
		return Money{}, ErrOverflow
	}
	return Money{amount: m.amount + o.amount, currency: m.currency}, nil
}

func (m Money) Sub(o Money) (Money, error) {
	if m.currency != o.currency {
		return Money{}, ErrCurrencyMismatch
	}
	if overflowAdd(m.amount, -o.amount) {
		return Money{}, ErrOverflow
	}
	return Money{amount: m.amount - o.amount, currency: m.currency}, nil
}

func (m Money) Mul(k int64) (Money, error) {
	if k == 0 {
		return Money{currency: m.currency}, nil
	}
	if overflowMul(m.amount, k) {
		return Money{}, ErrOverflow
	}
	return Money{amount: m.amount * k, currency: m.currency}, nil
}

// MulRatio multiplies by numerator/denominator with rounding
func (m Money) MulRatio(num, den int64, r RoundingMode) (Money, error) {
	if den == 0 {
		return Money{}, ErrDivisionByZero
	}
	if overflowMul(m.amount, num) {
		return Money{}, ErrOverflow
	}
	result := (m.amount * num) / den
	remainder := (m.amount * num) % den
	if remainder != 0 {
		result = applyRounding(result, remainder, den, r)
	}
	return Money{amount: result, currency: m.currency}, nil
}

// Percent calculates percentage of money
func (m Money) Percent(pct float64, r RoundingMode) Money {
	result := float64(m.amount) * pct / 100.0
	return Money{amount: roundFloat(result, r), currency: m.currency}
}

func (m Money) Div(k int64) (Money, error) {
	if k == 0 {
		return Money{}, ErrDivisionByZero
	}
	return Money{amount: m.amount / k, currency: m.currency}, nil
}

// Comparison

func (m Money) Cmp(o Money) (int, error) {
	if m.currency != o.currency {
		return 0, ErrCurrencyMismatch
	}
	switch {
	case m.amount < o.amount:
		return -1, nil
	case m.amount > o.amount:
		return 1, nil
	default:
		return 0, nil
	}
}

func appendAmount(dst []byte, v int64, decimals int8) []byte {
	pow := pow10(decimals)
	whole := v / pow
	frac := v % pow
	if frac < 0 {
		frac = -frac
	}

	dst = strconv.AppendInt(dst, whole, 10)

	if decimals > 0 {
		dst = append(dst, '.')
		f := strconv.AppendInt(nil, frac, 10)
		for i := len(f); i < int(decimals); i++ {
			dst = append(dst, '0')
		}
		dst = append(dst, f...)
	}
	return dst
}

func (m Money) MarshalJSON() ([]byte, error) {
	buf := bytes.NewBuffer(make([]byte, 0, 64))
	buf.WriteString(`{"currency":"`)
	buf.WriteString(m.currency.Code)
	buf.WriteString(`","amount":"`)
	buf.Write(appendAmount(nil, m.amount, m.currency.Decimals))
	buf.WriteString(`"}`)
	return buf.Bytes(), nil
}

func (m *Money) UnmarshalJSON(b []byte) error {
	var aux struct {
		Currency string `json:"currency"`
		Amount   string `json:"amount"`
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	c, ok := GetCurrency(aux.Currency)
	if !ok {
		return ErrInvalidCurrency
	}
	val, err := parseAmount(aux.Amount, c.Decimals)
	if err != nil {
		return err
	}
	m.currency = c
	m.amount = val
	return nil
}

var _ encoding.TextMarshaler = Money{}
var _ encoding.TextUnmarshaler = (*Money)(nil)

func (m Money) MarshalText() ([]byte, error) {
	return []byte(m.String()), nil
}

func (m *Money) UnmarshalText(b []byte) error {
	x, err := Parse(string(b))
	if err != nil {
		return err
	}
	*m = x
	return nil
}

func (m Money) Value() (driver.Value, error) {
	return m.String(), nil
}

func (m *Money) Scan(v any) error {
	switch x := v.(type) {
	case string:
		val, err := Parse(x)
		if err != nil {
			return err
		}
		*m = val
	case []byte:
		val, err := Parse(string(x))
		if err != nil {
			return err
		}
		*m = val
	case int64:
		if m.currency.Code == "" {
			return ErrInvalidCurrency
		}
		m.amount = x
	default:
		return ErrInvalidFormat
	}
	return nil
}

func Parse(s string, currency ...Currency) (Money, error) {
	parts := strings.Fields(strings.TrimSpace(s))
	if len(currency) > 0 {
		c := currency[0]
		if !c.IsValid() {
			return Money{}, ErrInvalidCurrency
		}
		amt, err := parseAmount(s, c.Decimals)
		if err != nil {
			return Money{}, err
		}
		return Money{amount: amt, currency: c}, nil
	}

	if len(parts) != 2 {
		return Money{}, ErrInvalidFormat
	}

	var (
		code  string
		value string
	)

	if _, ok := GetCurrency(parts[0]); ok {
		code, value = parts[0], parts[1]
	} else {
		code, value = parts[1], parts[0]
	}

	c, ok := GetCurrency(code)
	if !ok {
		return Money{}, ErrInvalidCurrency
	}

	amt, err := parseAmount(value, c.Decimals)
	if err != nil {
		return Money{}, err
	}

	return Money{amount: amt, currency: c}, nil
}

// ParseAny parses various types (string, int64, float64) into Money with the specified currency.
// If no currency is provided and the value is a string with currency info, it extracts it.
// Examples:
//   ParseAny("100.50", usd) → $100.50
//   ParseAny(100.50, usd) → $100.50
//   ParseAny(10050, usd) → $100.50 (treats int64 as minor units)
//   ParseAny("USD 100.50") → $100.50 (extracts currency from string)
func ParseAny(value any, currency ...Currency) (Money, error) {
	switch v := value.(type) {
	case string:
		return Parse(v, currency...)
	case int64:
		if len(currency) == 0 {
			return Money{}, ErrInvalidCurrency
		}
		c := currency[0]
		if !c.IsValid() {
			return Money{}, ErrInvalidCurrency
		}
		return NewFromMinor(v, c), nil
	case int:
		return ParseAny(int64(v), currency...)
	case float64:
		if len(currency) == 0 {
			return Money{}, ErrInvalidCurrency
		}
		c := currency[0]
		if !c.IsValid() {
			return Money{}, ErrInvalidCurrency
		}
		return NewFromFloat(v, c), nil
	case float32:
		return ParseAny(float64(v), currency...)
	default:
		return Money{}, ErrInvalidFormat
	}
}

func parseAmount(s string, decimals int8) (int64, error) {
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	}

	parts := strings.SplitN(s, ".", 2)
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, ErrInvalidFormat
	}

	var frac int64
	if len(parts) == 2 {
		f := parts[1]
		if len(f) > int(decimals) {
			f = f[:decimals]
		}
		for len(f) < int(decimals) {
			f += "0"
		}
		frac, err = strconv.ParseInt(f, 10, 64)
		if err != nil {
			return 0, ErrInvalidFormat
		}
	}

	val := whole*pow10(decimals) + frac
	if neg {
		val = -val
	}
	return val, nil
}

func overflowAdd(a, b int64) bool {
	if b > 0 && a > maxInt64-b {
		return true
	}
	if b < 0 && a < minInt64-b {
		return true
	}
	return false
}

func overflowMul(a, b int64) bool {
	if a == 0 || b == 0 {
		return false
	}
	// Convert to absolute values for the check
	absA := a
	if absA < 0 {
		absA = -absA
	}
	absB := b
	if absB < 0 {
		absB = -absB
	}

	// Check if multiplication would overflow
	if absA > maxInt64/absB {
		return true
	}
	return false
}

// New creates a new Money instance from a whole amount
func New(amount int64, currency Currency) Money {
	return Money{
		amount:   amount * pow10(currency.Decimals),
		currency: currency,
	}
}

// NewFromFloat creates Money from a float64 (use sparingly, prefer integer methods)
// Optional rounding mode defaults to HALF_UP if not provided
func NewFromFloat(amount float64, currency Currency, round ...RoundingMode) Money {
	roundMode := HALF_UP // default
	if len(round) > 0 {
		roundMode = round[0]
	}
	multiplier := float64(pow10(currency.Decimals))
	result := amount * multiplier
	return Money{
		amount:   roundFloat(result, roundMode),
		currency: currency,
	}
}

// NewFromMinor creates Money directly from the smallest unit (e.g., cents)
func NewFromMinor(amount int64, currency Currency) Money {
	return Money{
		amount:   amount,
		currency: currency,
	}
}

// Zero returns a zero Money value for the specified currency
func Zero(currency Currency) Money {
	return NewFromMinor(0, currency)
}

// ParseMoney parses a string like "USD 100.50" or "$100.50"
func ParseMoney(s string) (Money, error) {
	s = strings.TrimSpace(s)

	// Support country-prefixed symbol forms like "US$123.45" using ISO map (no hard-coded USD)
	if len(s) >= 3 && ((s[0] >= 'A' && s[0] <= 'Z') || (s[0] >= 'a' && s[0] <= 'z')) && ((s[1] >= 'A' && s[1] <= 'Z') || (s[1] >= 'a' && s[1] <= 'z')) {
		// try country-prefixed like "US$123.45"
		prefix := strings.ToUpper(s[:2])
		if iso, ok := GetISOCurrencyByCountryCode(prefix); ok {
			rest := s[2:]
			if strings.HasPrefix(rest, iso.Symbol) {
				if c, ok := GetCurrency(iso.Code); ok {
					amt := strings.TrimSpace(rest[len(iso.Symbol):])
					val, err := parseAmount(amt, c.Decimals)
					if err != nil {
						return Money{}, err
					}
					return Money{amount: val, currency: c}, nil
				}
			}
		}
	}

	// Try symbol-based parsing first (pick the longest matching symbol; ambiguous short symbols are rejected)
	registryMu.RLock()
	var best Currency
	bestLen := 0
	var candidates []Currency
	for _, currency := range registry {
		if currency.Symbol == "" {
			continue
		}
		if strings.HasPrefix(s, currency.Symbol) {
			candidates = append(candidates, currency)
			if len(currency.Symbol) > bestLen {
				best = currency
				bestLen = len(currency.Symbol)
			}
		}
		if strings.HasSuffix(s, currency.Symbol) {
			// suffix matches are considered only if no prefix match
			if bestLen == 0 && len(currency.Symbol) > bestLen {
				best = currency
				bestLen = len(currency.Symbol)
			}
		}
	}

	if bestLen > 0 {
		// If there are multiple candidates for a short symbol (e.g. "$"), consider that ambiguous
		if len(candidates) > 1 && bestLen == 1 {
			registryMu.RUnlock()
			return Money{}, ErrInvalidCurrency
		}

		// otherwise use the best (longest) match
		amt := strings.TrimSpace(s[len(best.Symbol):])
		registryMu.RUnlock()
		val, err := parseAmount(amt, best.Decimals)
		if err != nil {
			return Money{}, err
		}
		return Money{amount: val, currency: best}, nil
	}

	registryMu.RUnlock()

	// Fall back to code-based parsing
	parts := strings.Fields(s)
	if len(parts) != 2 {
		return Money{}, ErrInvalidFormat
	}

	var (
		amountStr string
		currency  Currency
		ok        bool
	)

	if currency, ok = GetCurrency(parts[0]); ok {
		amountStr = parts[1]
	} else if currency, ok = GetCurrency(parts[1]); ok {
		amountStr = parts[0]
	} else {
		return Money{}, ErrInvalidCurrency
	}

	amount, err := parseAmount(amountStr, currency.Decimals)
	if err != nil {
		return Money{}, err
	}

	return Money{amount: amount, currency: currency}, nil
}

// pow10 calculates 10^n without allocation
func pow10(n int8) int64 {
	if n == 0 {
		return 1
	}
	result := int64(10)
	for i := int8(1); i < n; i++ {
		result *= 10
	}
	return result
}
