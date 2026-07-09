package money

import (
	"sync"
	"time"
)

// FXRate represents an immutable foreign exchange rate.
// Rate is fixed-point: Rate / 10^Precision target major units per one source major unit.
type FXRate struct {
	From      Currency
	To        Currency
	Rate      int64 // fixed-point rate, e.g. 1500000 with Precision 4 means 150.0000
	Precision int8  // decimal places for Rate
	Timestamp time.Time
}

// FXRateStore provides thread-safe rate storage.
type FXRateStore struct {
	mu    sync.RWMutex
	rates map[string][]FXRate // key: "FROM_TO"
}

func NewFXRateStore() *FXRateStore {
	return &FXRateStore{rates: make(map[string][]FXRate)}
}

// NewFXRate validates and constructs a fixed-point FX rate.
func NewFXRate(from, to Currency, rate int64, precision int8, ts time.Time) (FXRate, error) {
	if err := validateCurrency(from); err != nil {
		return FXRate{}, err
	}
	if err := validateCurrency(to); err != nil {
		return FXRate{}, err
	}
	if rate <= 0 {
		return FXRate{}, ErrInvalidAmount
	}
	if err := validateDecimals(precision); err != nil {
		return FXRate{}, err
	}
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	return FXRate{From: from, To: to, Rate: rate, Precision: precision, Timestamp: ts}, nil
}

func fxKey(from, to Currency) string { return from.Code + "_" + to.Code }

func (s *FXRateStore) SetRate(rate FXRate) error {
	if _, err := NewFXRate(rate.From, rate.To, rate.Rate, rate.Precision, rate.Timestamp); err != nil {
		return err
	}
	if rate.Timestamp.IsZero() {
		rate.Timestamp = time.Now().UTC()
	}

	key := fxKey(rate.From, rate.To)
	s.mu.Lock()
	defer s.mu.Unlock()
	rates := s.rates[key]

	inserted := false
	for i, r := range rates {
		if rate.Timestamp.Before(r.Timestamp) {
			rates = append(rates, FXRate{})
			copy(rates[i+1:], rates[i:])
			rates[i] = rate
			inserted = true
			break
		}
	}
	if !inserted {
		rates = append(rates, rate)
	}
	s.rates[key] = rates
	return nil
}

// MustSetRate preserves older fire-and-forget usage while failing fast on invalid rate data.
func (s *FXRateStore) MustSetRate(rate FXRate) {
	if err := s.SetRate(rate); err != nil {
		panic(err)
	}
}

func (s *FXRateStore) GetRate(from, to Currency, at time.Time) (FXRate, bool) {
	key := fxKey(from, to)
	s.mu.RLock()
	rates := s.rates[key]
	s.mu.RUnlock()

	if len(rates) == 0 {
		return FXRate{}, false
	}
	if at.IsZero() {
		at = time.Now().UTC()
	}
	for i := len(rates) - 1; i >= 0; i-- {
		if !rates[i].Timestamp.After(at) {
			return rates[i], true
		}
	}
	return rates[0], true
}

func (s *FXRateStore) GetLatestRate(from, to Currency) (FXRate, bool) {
	key := fxKey(from, to)
	s.mu.RLock()
	rates := s.rates[key]
	s.mu.RUnlock()
	if len(rates) == 0 {
		return FXRate{}, false
	}
	return rates[len(rates)-1], true
}

// ConvertFX converts money using an FX rate with decimal-scale normalization.
// Formula: target_minor = round(source_minor * rate * 10^target_decimals / (10^source_decimals * 10^rate_precision)).
func ConvertFX(m Money, rate FXRate, rounding RoundingMode) (Money, error) {
	if !sameCurrency(m.currency, rate.From) {
		return Money{}, ErrCurrencyMismatch
	}
	if rate.Rate <= 0 {
		return Money{}, ErrInvalidAmount
	}
	if err := validateCurrency(rate.To); err != nil {
		return Money{}, err
	}
	fromScale := pow10(rate.From.Decimals)
	toScale := pow10(rate.To.Decimals)
	rateScale := pow10(rate.Precision)
	result, err := mulDivRoundMany([]int64{m.amount, rate.Rate, toScale}, []int64{fromScale, rateScale}, rounding)
	if err != nil {
		return Money{}, err
	}
	return Money{amount: result, currency: rate.To}, nil
}

func (s *FXRateStore) ConvertFXAt(m Money, to Currency, at time.Time, rounding RoundingMode) (Money, error) {
	if sameCurrency(m.currency, to) {
		return Money{amount: m.amount, currency: to}, nil
	}
	rate, ok := s.GetRate(m.currency, to, at)
	if !ok {
		return Money{}, ErrInvalidFXPath
	}
	return ConvertFX(m, rate, rounding)
}

func (r FXRate) IsValidRate(maxAge time.Duration) bool {
	if r.Rate <= 0 || validateCurrency(r.From) != nil || validateCurrency(r.To) != nil || validateDecimals(r.Precision) != nil {
		return false
	}
	if maxAge > 0 && time.Since(r.Timestamp) > maxAge {
		return false
	}
	return true
}
