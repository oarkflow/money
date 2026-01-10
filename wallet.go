package money

import (
	"sort"
	"sync"
	"time"
)

// Wallet holds multiple currency balances
type Wallet struct {
	mu       sync.RWMutex
	balances map[string]Money
	fxStore  *FXRateStore
}

// NewWallet creates a new multi-currency wallet
func NewWallet(fxStore *FXRateStore) *Wallet {
	return &Wallet{
		balances: make(map[string]Money),
		fxStore:  fxStore,
	}
}

// Add adds money to wallet
func (w *Wallet) Add(m Money) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	existing, ok := w.balances[m.currency.Code]
	if !ok {
		w.balances[m.currency.Code] = m
		return nil
	}

	result, err := existing.Add(m)
	if err != nil {
		return err
	}

	w.balances[m.currency.Code] = result
	return nil
}

// Sub subtracts money from wallet
func (w *Wallet) Sub(m Money) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	existing, ok := w.balances[m.currency.Code]
	if !ok {
		return ErrInvalidAmount
	}

	result, err := existing.Sub(m)
	if err != nil {
		return err
	}

	w.balances[m.currency.Code] = result
	return nil
}

// Balance returns balance for currency
func (w *Wallet) Balance(currency Currency) Money {
	w.mu.RLock()
	defer w.mu.RUnlock()

	if balance, ok := w.balances[currency.Code]; ok {
		return balance
	}
	return Money{currency: currency}
}

// Balances returns all balances
func (w *Wallet) Balances() []Money {
	w.mu.RLock()
	defer w.mu.RUnlock()

	result := make([]Money, 0, len(w.balances))
	for _, balance := range w.balances {
		result = append(result, balance)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].currency.Code < result[j].currency.Code
	})

	return result
}

// TotalIn converts all balances to target currency
func (w *Wallet) TotalIn(currency Currency, rounding RoundingMode) (Money, error) {
	w.mu.RLock()
	balances := make([]Money, 0, len(w.balances))
	for _, balance := range w.balances {
		balances = append(balances, balance)
	}
	w.mu.RUnlock()

	total := Money{currency: currency}

	for _, balance := range balances {
		if balance.currency == currency {
			result, err := total.Add(balance)
			if err != nil {
				return Money{}, err
			}
			total = result
		} else if w.fxStore != nil {
			converted, err := w.fxStore.ConvertFXAt(balance, currency, time.Now(), rounding)
			if err != nil {
				return Money{}, err
			}
			result, err := total.Add(converted)
			if err != nil {
				return Money{}, err
			}
			total = result
		}
	}

	return total, nil
}

// Aggregation functions for slices of Money

// Sum adds all money values (must be same currency)
func Sum(amounts []Money) (Money, error) {
	if len(amounts) == 0 {
		return Money{}, ErrInvalidAmount
	}

	result := amounts[0]
	for i := 1; i < len(amounts); i++ {
		sum, err := result.Add(amounts[i])
		if err != nil {
			return Money{}, err
		}
		result = sum
	}

	return result, nil
}

// Average calculates average of money values
func Average(amounts []Money, rounding RoundingMode) (Money, error) {
	if len(amounts) == 0 {
		return Money{}, ErrInvalidAmount
	}

	sum, err := Sum(amounts)
	if err != nil {
		return Money{}, err
	}

	n := int64(len(amounts))
	avgAmount := sum.amount / n
	remainder := sum.amount % n

	if remainder != 0 {
		avgAmount = applyRounding(avgAmount, remainder, n, rounding)
	}

	return Money{amount: avgAmount, currency: sum.currency}, nil
}

// Min returns minimum money value
func Min(amounts []Money) (Money, error) {
	if len(amounts) == 0 {
		return Money{}, ErrInvalidAmount
	}

	min := amounts[0]
	for i := 1; i < len(amounts); i++ {
		cmp, err := min.Cmp(amounts[i])
		if err != nil {
			return Money{}, err
		}
		if cmp > 0 {
			min = amounts[i]
		}
	}

	return min, nil
}

// Max returns maximum money value
func Max(amounts []Money) (Money, error) {
	if len(amounts) == 0 {
		return Money{}, ErrInvalidAmount
	}

	max := amounts[0]
	for i := 1; i < len(amounts); i++ {
		cmp, err := max.Cmp(amounts[i])
		if err != nil {
			return Money{}, err
		}
		if cmp < 0 {
			max = amounts[i]
		}
	}

	return max, nil
}
