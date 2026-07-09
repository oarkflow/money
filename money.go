package money

import (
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
	return sameCurrency(c, other)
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
	return validateCurrency(c) == nil
}

var (
	ErrCurrencyMismatch    = errors.New("currency mismatch")
	ErrDivisionByZero      = errors.New("division by zero")
	ErrInvalidAmount       = errors.New("invalid amount")
	ErrOverflow            = errors.New("arithmetic overflow")
	ErrInvalidCurrency     = errors.New("invalid currency")
	ErrInvalidFormat       = errors.New("invalid format")
	ErrTooManyTaxSteps     = errors.New("too many tax steps")
	ErrInvalidFXPath       = errors.New("invalid fx path")
	ErrCorruptProto        = errors.New("protobuf payload corrupt")
	ErrCorruptFlatbuf      = errors.New("flatbuffer payload corrupt")
	ErrSmallBuffer         = errors.New("buffer too small")
	ErrInsufficientFunds   = errors.New("insufficient funds")
	ErrDuplicateEntry      = errors.New("duplicate ledger entry")
	ErrIdempotencyConflict = errors.New("idempotency conflict")
	ErrAlreadyReversed     = errors.New("ledger entry already reversed")
	ErrVersionConflict     = errors.New("version conflict")
)

const (
	maxInt64 = 1<<63 - 1
	minInt64 = -1 << 63
)

var (
	registryMu     sync.RWMutex
	registry       = map[string]Currency{}
	registryFrozen bool
)

// FreezeCurrencyRegistry prevents later currency registration or metadata mutation.
// Call this after application startup in systems that require immutable currency reference data.
func FreezeCurrencyRegistry() {
	registryMu.Lock()
	registryFrozen = true
	registryMu.Unlock()
}

func CurrencyRegistryFrozen() bool {
	registryMu.RLock()
	frozen := registryFrozen
	registryMu.RUnlock()
	return frozen
}

func RegisterCurrency(code string, decimals int8) Currency {
	c, err := RegisterCurrencyStrict(code, decimals)
	if err != nil {
		panic(err)
	}
	return c
}

func RegisterCurrencyFull(code, symbol, name string, decimals int8) Currency {
	c, err := RegisterCurrencyFullStrict(code, symbol, name, decimals)
	if err != nil {
		panic(err)
	}
	return c
}

func RegisterCurrencyStrict(code string, decimals int8) (Currency, error) {
	return RegisterCurrencyFullStrict(code, "", "", decimals)
}

func RegisterCurrencyFullStrict(code, symbol, name string, decimals int8) (Currency, error) {
	c, err := newCurrencyChecked(code, decimals, symbol, name)
	if err != nil {
		return Currency{}, err
	}
	registryMu.Lock()
	defer registryMu.Unlock()
	if registryFrozen {
		if existing, ok := registry[c.Code]; ok && existing == c {
			return existing, nil
		}
		return Currency{}, ErrInvalidCurrency
	}
	if existing, ok := registry[c.Code]; ok {
		if existing.Decimals != c.Decimals {
			return Currency{}, ErrInvalidCurrency
		}
		// Preserve existing reference metadata instead of degrading it with a later minimal registration.
		if c.Symbol == "" {
			c.Symbol = existing.Symbol
		}
		if c.Name == "" {
			c.Name = existing.Name
		}
	}
	registry[c.Code] = c
	return c, nil
}

func newCurrencyChecked(code string, decimals int8, symbol, name string) (Currency, error) {
	code, err := normalizeCurrencyCodeStrict(code)
	if err != nil {
		return Currency{}, err
	}
	if err := validateDecimals(decimals); err != nil {
		return Currency{}, err
	}
	return Currency{Code: code, Decimals: decimals, Symbol: symbol, Name: name}, nil
}

func GetCurrency(code string) (Currency, bool) {
	code, err := normalizeCurrencyCodeStrict(code)
	if err != nil {
		return Currency{}, false
	}
	registryMu.RLock()
	c, ok := registry[code]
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

func (m Money) Minor() int64  { return m.amount }
func (m Money) Amount() int64 { return m.amount / pow10(m.currency.Decimals) }
func (m Money) Float64() float64 {
	return float64(m.amount) / float64(pow10(m.currency.Decimals))
}
func (m Money) Currency() Currency { return m.currency }
func (m Money) IsZero() bool       { return m.amount == 0 }
func (m Money) IsPositive() bool   { return m.amount > 0 }
func (m Money) IsNegative() bool   { return m.amount < 0 }
func (m Money) Abs() Money {
	v, err := safeAbs64(m.amount)
	if err != nil {
		panic(err)
	}
	return Money{v, m.currency}
}

func (m Money) AbsChecked() (Money, error) {
	v, err := safeAbs64(m.amount)
	if err != nil {
		return Money{}, err
	}
	return Money{v, m.currency}, nil
}

func (m Money) Neg() Money {
	v, err := checkedNeg64(m.amount)
	if err != nil {
		panic(err)
	}
	return Money{v, m.currency}
}

func (m Money) NegChecked() (Money, error) {
	v, err := checkedNeg64(m.amount)
	if err != nil {
		return Money{}, err
	}
	return Money{v, m.currency}, nil
}

func (m Money) Equals(o Money) bool {
	return m.amount == o.amount && sameCurrency(m.currency, o.currency)
}

// WithCurrency returns a new Money with a different currency.
// The numeric value (minor units) remains the same.
// This is useful when you need to reinterpret the same numeric value as a different currency.
// Example: $100.50 (10050 cents) → €100.50 (10050 cents)
func (m Money) WithCurrency(currency Currency) Money {
	return Money{amount: m.amount, currency: currency}
}

// Arithmetic

func (m Money) Add(o Money) (Money, error) {
	if !sameCurrency(m.currency, o.currency) {
		return Money{}, ErrCurrencyMismatch
	}
	if overflowAdd(m.amount, o.amount) {
		return Money{}, ErrOverflow
	}
	return Money{amount: m.amount + o.amount, currency: m.currency}, nil
}

func (m Money) Sub(o Money) (Money, error) {
	if !sameCurrency(m.currency, o.currency) {
		return Money{}, ErrCurrencyMismatch
	}
	neg, err := checkedNeg64(o.amount)
	if err != nil {
		return Money{}, err
	}
	if overflowAdd(m.amount, neg) {
		return Money{}, ErrOverflow
	}
	return Money{amount: m.amount + neg, currency: m.currency}, nil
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
	result, err := mulDivRound(m.amount, num, den, r)
	if err != nil {
		return Money{}, err
	}
	return Money{amount: result, currency: m.currency}, nil
}

// Percent calculates percentage of money using a float64 compatibility API.
// Prefer PercentBPS or MulRatio for audited financial paths.
func (m Money) Percent(pct float64, r RoundingMode) Money {
	result, err := roundFloatChecked(float64(m.amount)*pct/100.0, r)
	if err != nil {
		panic(err)
	}
	return Money{amount: result, currency: m.currency}
}

// PercentBPS calculates a percentage using basis points: 100 = 1%, 10000 = 100%.
func (m Money) PercentBPS(bps int64, r RoundingMode) (Money, error) {
	if bps < 0 {
		return Money{}, ErrInvalidAmount
	}
	result, err := mulDivRound(m.amount, bps, 10000, r)
	if err != nil {
		return Money{}, err
	}
	return Money{amount: result, currency: m.currency}, nil
}

func (m Money) Div(k int64) (Money, error) {
	result, err := checkedDivRound(m.amount, k, TRUNC)
	if err != nil {
		return Money{}, err
	}
	return Money{amount: result, currency: m.currency}, nil
}

func (m Money) DivRound(k int64, r RoundingMode) (Money, error) {
	result, err := checkedDivRound(m.amount, k, r)
	if err != nil {
		return Money{}, err
	}
	return Money{amount: result, currency: m.currency}, nil
}

// Comparison

func (m Money) Cmp(o Money) (int, error) {
	if !sameCurrency(m.currency, o.currency) {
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
	pow := uint64(pow10(decimals))
	uv := uint64(v)
	if v < 0 {
		dst = append(dst, '-')
		uv = uint64(-(v + 1)) + 1
	}

	whole := uv / pow
	frac := uv % pow
	dst = strconv.AppendUint(dst, whole, 10)

	if decimals > 0 {
		dst = append(dst, '.')
		f := strconv.AppendUint(nil, frac, 10)
		for i := len(f); i < int(decimals); i++ {
			dst = append(dst, '0')
		}
		dst = append(dst, f...)
	}
	return dst
}

// Canonical returns the stable wire/storage representation: "CODE amount".
func (m Money) Canonical() string {
	buf := make([]byte, 0, 4+24)
	buf = append(buf, m.currency.Code...)
	buf = append(buf, ' ')
	buf = appendAmount(buf, m.amount, m.currency.Decimals)
	return string(buf)
}

func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Currency string `json:"currency"`
		Amount   string `json:"amount"`
		Minor    int64  `json:"minor"`
		Scale    int8   `json:"scale"`
	}{
		Currency: m.currency.Code,
		Amount:   string(appendAmount(nil, m.amount, m.currency.Decimals)),
		Minor:    m.amount,
		Scale:    m.currency.Decimals,
	})
}

func (m *Money) UnmarshalJSON(b []byte) error {
	var aux struct {
		Currency string `json:"currency"`
		Amount   string `json:"amount"`
		Minor    *int64 `json:"minor"`
		Scale    *int8  `json:"scale"`
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	c, ok := GetCurrency(aux.Currency)
	if !ok {
		return ErrInvalidCurrency
	}
	if aux.Scale != nil && *aux.Scale != c.Decimals {
		return ErrInvalidCurrency
	}
	if aux.Amount == "" {
		if aux.Minor == nil {
			return ErrInvalidFormat
		}
		m.currency = c
		m.amount = *aux.Minor
		return nil
	}
	val, err := parseAmount(aux.Amount, c.Decimals)
	if err != nil {
		return err
	}
	if aux.Minor != nil && *aux.Minor != val {
		return ErrInvalidAmount
	}
	m.currency = c
	m.amount = val
	return nil
}

var _ encoding.TextMarshaler = Money{}
var _ encoding.TextUnmarshaler = (*Money)(nil)

func (m Money) MarshalText() ([]byte, error) {
	return []byte(m.Canonical()), nil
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
	return m.Canonical(), nil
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
//
//	ParseAny("100.50", usd) → $100.50
//	ParseAny(100.50, usd) → $100.50
//	ParseAny(10050, usd) → $100.50 (treats int64 as minor units)
//	ParseAny("USD 100.50") → $100.50 (extracts currency from string)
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
	if err := validateDecimals(decimals); err != nil {
		return 0, err
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ErrInvalidFormat
	}

	neg := false
	if s[0] == '-' || s[0] == '+' {
		neg = s[0] == '-'
		s = s[1:]
		if s == "" {
			return 0, ErrInvalidFormat
		}
	}

	parts := strings.Split(s, ".")
	if len(parts) > 2 || parts[0] == "" {
		return 0, ErrInvalidFormat
	}
	for _, ch := range parts[0] {
		if ch < '0' || ch > '9' {
			return 0, ErrInvalidFormat
		}
	}

	pow := pow10(decimals)
	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, ErrInvalidFormat
	}
	if overflowMul(whole, pow) {
		return 0, ErrOverflow
	}
	val := whole * pow

	if len(parts) == 2 {
		fracStr := parts[1]
		if fracStr == "" || len(fracStr) > int(decimals) {
			return 0, ErrInvalidFormat
		}
		for _, ch := range fracStr {
			if ch < '0' || ch > '9' {
				return 0, ErrInvalidFormat
			}
		}
		for len(fracStr) < int(decimals) {
			fracStr += "0"
		}
		frac, err := strconv.ParseInt(fracStr, 10, 64)
		if err != nil {
			return 0, ErrInvalidFormat
		}
		if overflowAdd(val, frac) {
			return 0, ErrOverflow
		}
		val += frac
	}
	if neg {
		if val == minInt64 {
			return 0, ErrOverflow
		}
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
	if a > 0 {
		if b > 0 {
			return a > maxInt64/b
		}
		return b < minInt64/a
	}
	if b > 0 {
		return a < minInt64/b
	}
	return b < maxInt64/a
}

// New creates a new Money instance from a whole amount.
// It panics on invalid currency or overflow. Use NewChecked for error-returning construction.
func New(amount int64, currency Currency) Money {
	m, err := NewChecked(amount, currency)
	if err != nil {
		panic(err)
	}
	return m
}

// NewChecked creates a new Money instance from a whole amount and returns errors instead of panicking.
func NewChecked(amount int64, currency Currency) (Money, error) {
	if err := validateCurrency(currency); err != nil {
		return Money{}, err
	}
	pow := pow10(currency.Decimals)
	if overflowMul(amount, pow) {
		return Money{}, ErrOverflow
	}
	return Money{amount: amount * pow, currency: currency}, nil
}

// NewFromFloat creates Money from a float64 compatibility API.
// Prefer Parse, NewChecked, NewFromMinor, or MulRatio for audited financial paths.
func NewFromFloat(amount float64, currency Currency, round ...RoundingMode) Money {
	m, err := NewFromFloatChecked(amount, currency, round...)
	if err != nil {
		panic(err)
	}
	return m
}

// NewFromFloatChecked creates Money from a float64 and returns errors on invalid input/overflow.
func NewFromFloatChecked(amount float64, currency Currency, round ...RoundingMode) (Money, error) {
	if err := validateCurrency(currency); err != nil {
		return Money{}, err
	}
	roundMode := HALF_UP
	if len(round) > 0 {
		roundMode = round[0]
	}
	multiplier := float64(pow10(currency.Decimals))
	minor, err := roundFloatChecked(amount*multiplier, roundMode)
	if err != nil {
		return Money{}, err
	}
	return Money{amount: minor, currency: currency}, nil
}

// NewFromMinor creates Money directly from the smallest unit (e.g., cents).
// It panics on invalid currency. Use NewFromMinorChecked for error-returning construction.
func NewFromMinor(amount int64, currency Currency) Money {
	m, err := NewFromMinorChecked(amount, currency)
	if err != nil {
		panic(err)
	}
	return m
}

func NewFromMinorChecked(amount int64, currency Currency) (Money, error) {
	return checkedMoney(amount, currency)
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
	return mustPow10(n)
}
