package money

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Money represents a monetary value following Fowler's Money pattern.
// Amount is stored as the smallest unit (e.g., cents) to avoid floating point issues.
// Implements: Stringer, sql.Scanner, driver.Valuer, json.Marshaler, json.Unmarshaler
type Money struct {
	amount   int64
	currency Currency
}

// Currency represents a currency with its decimal places
type Currency struct {
	Code     string
	Decimals int8
}

// Common currencies
var (
	USD = Currency{Code: "USD", Decimals: 2}
	EUR = Currency{Code: "EUR", Decimals: 2}
	GBP = Currency{Code: "GBP", Decimals: 2}
	JPY = Currency{Code: "JPY", Decimals: 0}
	CHF = Currency{Code: "CHF", Decimals: 2}
	CNY = Currency{Code: "CNY", Decimals: 2}
	BTC = Currency{Code: "BTC", Decimals: 8}

	currencyMap = map[string]Currency{
		"USD": USD,
		"EUR": EUR,
		"GBP": GBP,
		"JPY": JPY,
		"CHF": CHF,
		"CNY": CNY,
		"BTC": BTC,
	}
)

var (
	ErrCurrencyMismatch = errors.New("currency mismatch")
	ErrDivisionByZero   = errors.New("division by zero")
	ErrInvalidAmount    = errors.New("invalid amount")
	ErrOverflow         = errors.New("arithmetic overflow")
	ErrInvalidCurrency  = errors.New("invalid currency")
	ErrInvalidFormat    = errors.New("invalid format")
)

const (
	maxInt64 = 1<<63 - 1
	minInt64 = -1 << 63
)

// New creates a new Money instance from a whole amount
func New(amount int64, currency Currency) Money {
	return Money{
		amount:   amount * pow10(currency.Decimals),
		currency: currency,
	}
}

// NewFromFloat creates Money from a float64 (use sparingly, prefer integer methods)
func NewFromFloat(amount float64, currency Currency) Money {
	multiplier := float64(pow10(currency.Decimals))
	return Money{
		amount:   int64(amount*multiplier + 0.5), // Round to nearest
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

// ParseMoney parses a string like "USD 100.50" or "100.50 USD"
func ParseMoney(s string) (Money, error) {
	s = strings.TrimSpace(s)
	parts := strings.Fields(s)

	if len(parts) != 2 {
		return Money{}, ErrInvalidFormat
	}

	var currCode, amountStr string

	// Try "USD 100.50" format
	if curr, ok := currencyMap[parts[0]]; ok {
		currCode = parts[0]
		amountStr = parts[1]
		_ = curr
	} else if curr, ok := currencyMap[parts[1]]; ok {
		// Try "100.50 USD" format
		currCode = parts[1]
		amountStr = parts[0]
		_ = curr
	} else {
		return Money{}, ErrInvalidCurrency
	}

	currency := currencyMap[currCode]

	// Parse amount
	dotIndex := strings.Index(amountStr, ".")
	var amount int64

	if dotIndex == -1 {
		// No decimal point
		whole, err := strconv.ParseInt(amountStr, 10, 64)
		if err != nil {
			return Money{}, ErrInvalidFormat
		}
		amount = whole * pow10(currency.Decimals)
	} else {
		// Has decimal point
		wholePart := amountStr[:dotIndex]
		fracPart := amountStr[dotIndex+1:]

		whole, err := strconv.ParseInt(wholePart, 10, 64)
		if err != nil {
			return Money{}, ErrInvalidFormat
		}

		// Pad or truncate fractional part
		if len(fracPart) > int(currency.Decimals) {
			fracPart = fracPart[:currency.Decimals]
		} else {
			for len(fracPart) < int(currency.Decimals) {
				fracPart += "0"
			}
		}

		frac, err := strconv.ParseInt(fracPart, 10, 64)
		if err != nil {
			return Money{}, ErrInvalidFormat
		}

		amount = whole*pow10(currency.Decimals) + frac
		if whole < 0 {
			amount = whole*pow10(currency.Decimals) - frac
		}
	}

	return Money{amount: amount, currency: currency}, nil
}

// Amount returns the whole amount (e.g., dollars, not cents)
func (m Money) Amount() int64 {
	return m.amount / pow10(m.currency.Decimals)
}

// MinorAmount returns the amount in smallest units (e.g., cents)
func (m Money) MinorAmount() int64 {
	return m.amount
}

// Currency returns the currency
func (m Money) Currency() Currency {
	return m.currency
}

// Add adds two Money values (zero allocation)
func (m Money) Add(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrencyMismatch
	}

	// Check for overflow
	if (other.amount > 0 && m.amount > maxInt64-other.amount) ||
		(other.amount < 0 && m.amount < minInt64-other.amount) {
		return Money{}, ErrOverflow
	}

	return Money{
		amount:   m.amount + other.amount,
		currency: m.currency,
	}, nil
}

// Sub subtracts two Money values (zero allocation)
func (m Money) Sub(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, ErrCurrencyMismatch
	}

	// Check for overflow
	if (other.amount < 0 && m.amount > maxInt64+other.amount) ||
		(other.amount > 0 && m.amount < minInt64+other.amount) {
		return Money{}, ErrOverflow
	}

	return Money{
		amount:   m.amount - other.amount,
		currency: m.currency,
	}, nil
}

// Mul multiplies Money by an integer (zero allocation)
func (m Money) Mul(multiplier int64) (Money, error) {
	if multiplier == 0 {
		return Money{currency: m.currency}, nil
	}

	// Check for overflow
	if m.amount > 0 && multiplier > 0 && m.amount > maxInt64/multiplier {
		return Money{}, ErrOverflow
	}
	if m.amount < 0 && multiplier < 0 && m.amount < maxInt64/multiplier {
		return Money{}, ErrOverflow
	}
	if m.amount > 0 && multiplier < 0 && m.amount > minInt64/multiplier {
		return Money{}, ErrOverflow
	}
	if m.amount < 0 && multiplier > 0 && m.amount < minInt64/multiplier {
		return Money{}, ErrOverflow
	}

	return Money{
		amount:   m.amount * multiplier,
		currency: m.currency,
	}, nil
}

// Div divides Money by an integer (zero allocation)
func (m Money) Div(divisor int64) (Money, error) {
	if divisor == 0 {
		return Money{}, ErrDivisionByZero
	}

	return Money{
		amount:   m.amount / divisor,
		currency: m.currency,
	}, nil
}

// Split divides Money into n parts (handles remainder by adding to first)
func (m Money) Split(n int) ([]Money, error) {
	if n <= 0 {
		return nil, ErrInvalidAmount
	}

	result := make([]Money, n)
	perPart := m.amount / int64(n)
	remainder := m.amount % int64(n)

	if remainder < 0 {
		remainder = -remainder
	}

	for i := 0; i < n; i++ {
		result[i] = Money{
			amount:   perPart,
			currency: m.currency,
		}
		if int64(i) < remainder {
			if m.amount >= 0 {
				result[i].amount++
			} else {
				result[i].amount--
			}
		}
	}

	return result, nil
}

// Allocate distributes Money according to ratios
func (m Money) Allocate(ratios ...int64) ([]Money, error) {
	if len(ratios) == 0 {
		return nil, ErrInvalidAmount
	}

	var total int64
	for _, r := range ratios {
		if r < 0 {
			return nil, ErrInvalidAmount
		}
		total += r
	}

	if total == 0 {
		return nil, ErrInvalidAmount
	}

	result := make([]Money, len(ratios))
	var allocated int64

	for i, ratio := range ratios {
		share := (m.amount * ratio) / total
		result[i] = Money{
			amount:   share,
			currency: m.currency,
		}
		allocated += share
	}

	// Distribute remainder to first elements
	remainder := m.amount - allocated
	if remainder < 0 {
		remainder = -remainder
		for i := 0; i < int(remainder); i++ {
			result[i].amount--
		}
	} else {
		for i := 0; i < int(remainder); i++ {
			result[i].amount++
		}
	}

	return result, nil
}

// Compare compares two Money values
// Returns: -1 if m < other, 0 if m == other, 1 if m > other
func (m Money) Compare(other Money) (int, error) {
	if m.currency != other.currency {
		return 0, ErrCurrencyMismatch
	}

	if m.amount < other.amount {
		return -1, nil
	}
	if m.amount > other.amount {
		return 1, nil
	}
	return 0, nil
}

// IsZero returns true if amount is zero
func (m Money) IsZero() bool {
	return m.amount == 0
}

// IsPositive returns true if amount is positive
func (m Money) IsPositive() bool {
	return m.amount > 0
}

// IsNegative returns true if amount is negative
func (m Money) IsNegative() bool {
	return m.amount < 0
}

// Abs returns absolute value
func (m Money) Abs() Money {
	if m.amount < 0 {
		return Money{
			amount:   -m.amount,
			currency: m.currency,
		}
	}
	return m
}

// Neg returns negated value
func (m Money) Neg() Money {
	return Money{
		amount:   -m.amount,
		currency: m.currency,
	}
}

// String implements fmt.Stringer interface
func (m Money) String() string {
	var sb strings.Builder

	wholePart := m.amount / pow10(m.currency.Decimals)
	fractionalPart := m.amount % pow10(m.currency.Decimals)

	if fractionalPart < 0 {
		fractionalPart = -fractionalPart
	}

	sb.WriteString(m.currency.Code)
	sb.WriteString(" ")
	sb.WriteString(strconv.FormatInt(wholePart, 10))

	if m.currency.Decimals > 0 {
		sb.WriteString(".")
		format := fmt.Sprintf("%%0%dd", m.currency.Decimals)
		sb.WriteString(fmt.Sprintf(format, fractionalPart))
	}

	return sb.String()
}

// Float64 returns the amount as float64 (use for display only, not calculations)
func (m Money) Float64() float64 {
	return float64(m.amount) / float64(pow10(m.currency.Decimals))
}

// Equals checks if two Money values are equal
func (m Money) Equals(other Money) bool {
	return m.currency == other.currency && m.amount == other.amount
}

// MarshalJSON implements json.Marshaler interface
func (m Money) MarshalJSON() ([]byte, error) {
	type jsonMoney struct {
		Amount   string `json:"amount"`
		Currency string `json:"currency"`
	}

	// Format amount with proper decimals
	wholePart := m.amount / pow10(m.currency.Decimals)
	fractionalPart := m.amount % pow10(m.currency.Decimals)

	if fractionalPart < 0 {
		fractionalPart = -fractionalPart
	}

	var amountStr string
	if m.currency.Decimals > 0 {
		format := fmt.Sprintf("%%d.%%0%dd", m.currency.Decimals)
		amountStr = fmt.Sprintf(format, wholePart, fractionalPart)
	} else {
		amountStr = strconv.FormatInt(wholePart, 10)
	}

	jm := jsonMoney{
		Amount:   amountStr,
		Currency: m.currency.Code,
	}

	return json.Marshal(jm)
}

// UnmarshalJSON implements json.Unmarshaler interface
func (m *Money) UnmarshalJSON(data []byte) error {
	type jsonMoney struct {
		Amount   string `json:"amount"`
		Currency string `json:"currency"`
	}

	var jm jsonMoney
	if err := json.Unmarshal(data, &jm); err != nil {
		return err
	}

	currency, ok := currencyMap[jm.Currency]
	if !ok {
		return ErrInvalidCurrency
	}

	// Parse amount string
	dotIndex := strings.Index(jm.Amount, ".")
	var amount int64

	if dotIndex == -1 {
		// No decimal point
		whole, err := strconv.ParseInt(jm.Amount, 10, 64)
		if err != nil {
			return ErrInvalidFormat
		}
		amount = whole * pow10(currency.Decimals)
	} else {
		// Has decimal point
		wholePart := jm.Amount[:dotIndex]
		fracPart := jm.Amount[dotIndex+1:]

		whole, err := strconv.ParseInt(wholePart, 10, 64)
		if err != nil {
			return ErrInvalidFormat
		}

		// Pad or truncate fractional part
		if len(fracPart) > int(currency.Decimals) {
			fracPart = fracPart[:currency.Decimals]
		} else {
			for len(fracPart) < int(currency.Decimals) {
				fracPart += "0"
			}
		}

		frac, err := strconv.ParseInt(fracPart, 10, 64)
		if err != nil {
			return ErrInvalidFormat
		}

		amount = whole*pow10(currency.Decimals) + frac
		if whole < 0 {
			amount = whole*pow10(currency.Decimals) - frac
		}
	}

	m.amount = amount
	m.currency = currency

	return nil
}

// Scan implements sql.Scanner interface for reading from database
func (m *Money) Scan(value interface{}) error {
	if value == nil {
		*m = Money{}
		return nil
	}

	switch v := value.(type) {
	case int64:
		// Assumes database stores minor units with currency in separate column
		// This is a simple implementation - adjust based on your schema
		m.amount = v
		if m.currency.Code == "" {
			m.currency = USD // Default currency
		}
		return nil

	case []byte:
		// Parse string format "USD 100.50"
		parsed, err := ParseMoney(string(v))
		if err != nil {
			return err
		}
		*m = parsed
		return nil

	case string:
		// Parse string format "USD 100.50"
		parsed, err := ParseMoney(v)
		if err != nil {
			return err
		}
		*m = parsed
		return nil

	default:
		return fmt.Errorf("cannot scan type %T into Money", value)
	}
}

// Value implements driver.Valuer interface for writing to database
func (m Money) Value() (driver.Value, error) {
	// Store as string in format "USD 100.50" for portability
	// Alternative: store as minor units (int64) with separate currency column
	return m.String(), nil
}

// Helper functions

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

// Sum returns the sum of multiple Money values
func Sum(values ...Money) (Money, error) {
	if len(values) == 0 {
		return Money{}, ErrInvalidAmount
	}

	result := values[0]
	for i := 1; i < len(values); i++ {
		var err error
		result, err = result.Add(values[i])
		if err != nil {
			return Money{}, err
		}
	}

	return result, nil
}

// RegisterCurrency registers a custom currency
func RegisterCurrency(code string, decimals int8) Currency {
	curr := Currency{Code: code, Decimals: decimals}
	currencyMap[code] = curr
	return curr
}

// GetCurrency retrieves a registered currency by code
func GetCurrency(code string) (Currency, bool) {
	curr, ok := currencyMap[code]
	return curr, ok
}
