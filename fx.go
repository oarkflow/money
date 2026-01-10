package money

import (
	"sync"
	"time"
)

// FXRate represents an immutable foreign exchange rate
type FXRate struct {
	From      Currency
	To        Currency
	Rate      int64 // Rate in minor units with precision
	Precision int8  // Decimal places for rate
	Timestamp time.Time
}

// FXRateStore provides thread-safe rate storage
type FXRateStore struct {
	mu    sync.RWMutex
	rates map[string][]FXRate // key: "FROM_TO"
}

func NewFXRateStore() *FXRateStore {
	return &FXRateStore{
		rates: make(map[string][]FXRate),
	}
}

func (s *FXRateStore) SetRate(rate FXRate) {
	if rate.Timestamp.IsZero() {
		rate.Timestamp = time.Now()
	}

	key := rate.From.Code + "_" + rate.To.Code
	s.mu.Lock()
	rates := s.rates[key]

	// Insert in chronological order
	inserted := false
	for i, r := range rates {
		if rate.Timestamp.Before(r.Timestamp) {
			rates = append(rates[:i], append([]FXRate{rate}, rates[i:]...)...)
			inserted = true
			break
		}
	}
	if !inserted {
		rates = append(rates, rate)
	}

	s.rates[key] = rates
	s.mu.Unlock()
}

func (s *FXRateStore) GetRate(from, to Currency, at time.Time) (FXRate, bool) {
	key := from.Code + "_" + to.Code
	s.mu.RLock()
	rates := s.rates[key]
	s.mu.RUnlock()

	if len(rates) == 0 {
		return FXRate{}, false
	}

	// Find rate at or before timestamp
	for i := len(rates) - 1; i >= 0; i-- {
		if rates[i].Timestamp.Before(at) || rates[i].Timestamp.Equal(at) {
			return rates[i], true
		}
	}

	return rates[0], true // Return earliest if none found
}

func (s *FXRateStore) GetLatestRate(from, to Currency) (FXRate, bool) {
	key := from.Code + "_" + to.Code
	s.mu.RLock()
	rates := s.rates[key]
	s.mu.RUnlock()

	if len(rates) == 0 {
		return FXRate{}, false
	}

	return rates[len(rates)-1], true
}

// ConvertFX converts money using FX rate with rounding
func ConvertFX(m Money, rate FXRate, rounding RoundingMode) (Money, error) {
	if m.currency != rate.From {
		return Money{}, ErrCurrencyMismatch
	}

	if rate.Rate <= 0 {
		return Money{}, ErrInvalidAmount
	}

	// Convert: amount * rate / precision
	precision := pow10(rate.Precision)
	if overflowMul(m.amount, rate.Rate) {
		return Money{}, ErrOverflow
	}

	result := (m.amount * rate.Rate) / precision
	remainder := (m.amount * rate.Rate) % precision

	if remainder != 0 {
		result = applyRounding(result, remainder, precision, rounding)
	}

	return Money{amount: result, currency: rate.To}, nil
}

// ConvertFXAt converts money using historical rate
func (s *FXRateStore) ConvertFXAt(m Money, to Currency, at time.Time, rounding RoundingMode) (Money, error) {
	rate, ok := s.GetRate(m.currency, to, at)
	if !ok {
		return Money{}, ErrInvalidFXPath
	}

	return ConvertFX(m, rate, rounding)
}

// IsValidRate checks if rate is not zero or stale
func (r FXRate) IsValidRate(maxAge time.Duration) bool {
	if r.Rate <= 0 {
		return false
	}
	if maxAge > 0 && time.Since(r.Timestamp) > maxAge {
		return false
	}
	return true
}
