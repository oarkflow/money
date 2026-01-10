package money

// TaxType defines how tax is calculated
type TaxType int8

const (
	TaxInclusive TaxType = iota // Tax included in amount
	TaxExclusive                // Tax added to amount
)

// Tax represents a tax calculation
type Tax struct {
	Name     string
	Rate     int64 // Rate in basis points (10000 = 100%)
	Type     TaxType
	Rounding RoundingMode
}

// Fee represents a fee calculation
type Fee struct {
	Name     string
	Amount   Money   // Fixed amount
	Rate     int64   // Percentage in basis points
	Type     TaxType // Inclusive or exclusive
	Rounding RoundingMode
}

// TaxResult contains tax calculation results
type TaxResult struct {
	Base      Money
	Tax       Money
	Total     Money
	Breakdown []TaxBreakdown
}

type TaxBreakdown struct {
	Name   string
	Amount Money
}

// ApplyTax calculates tax on money
func (m Money) ApplyTax(tax Tax) (TaxResult, error) {
	switch tax.Type {
	case TaxExclusive:
		taxAmount := m.amount * tax.Rate / 10000
		if tax.Rate%10000 != 0 {
			remainder := (m.amount * tax.Rate) % 10000
			taxAmount = applyRounding(taxAmount, remainder, 10000, tax.Rounding)
		}

		taxMoney := Money{amount: taxAmount, currency: m.currency}
		total, err := m.Add(taxMoney)
		if err != nil {
			return TaxResult{}, err
		}

		return TaxResult{
			Base:      m,
			Tax:       taxMoney,
			Total:     total,
			Breakdown: []TaxBreakdown{{Name: tax.Name, Amount: taxMoney}},
		}, nil

	case TaxInclusive:
		// Base = Total / (1 + rate)
		divisor := 10000 + tax.Rate
		baseAmount := (m.amount * 10000) / divisor
		remainder := (m.amount * 10000) % divisor

		if remainder != 0 {
			baseAmount = applyRounding(baseAmount, remainder, divisor, tax.Rounding)
		}

		base := Money{amount: baseAmount, currency: m.currency}
		taxMoney, err := m.Sub(base)
		if err != nil {
			return TaxResult{}, err
		}

		return TaxResult{
			Base:      base,
			Tax:       taxMoney,
			Total:     m,
			Breakdown: []TaxBreakdown{{Name: tax.Name, Amount: taxMoney}},
		}, nil
	}

	return TaxResult{}, ErrInvalidAmount
}

// ApplyMultiTax applies multiple taxes in sequence
func (m Money) ApplyMultiTax(taxes []Tax) (TaxResult, error) {
	result := TaxResult{
		Base:      m,
		Total:     m,
		Breakdown: make([]TaxBreakdown, 0, len(taxes)),
	}

	current := m
	totalTax := Money{currency: m.currency}

	for _, tax := range taxes {
		taxResult, err := current.ApplyTax(tax)
		if err != nil {
			return TaxResult{}, err
		}

		result.Breakdown = append(result.Breakdown, TaxBreakdown{
			Name:   tax.Name,
			Amount: taxResult.Tax,
		})

		totalTax, err = totalTax.Add(taxResult.Tax)
		if err != nil {
			return TaxResult{}, err
		}

		if tax.Type == TaxExclusive {
			current = taxResult.Total
		}
	}

	result.Tax = totalTax
	result.Total = current
	return result, nil
}

// ApplyFee applies a fee to money
func (m Money) ApplyFee(fee Fee) (Money, Money, error) {
	var feeAmount Money

	if fee.Amount.currency.Code != "" {
		// Fixed fee
		if fee.Amount.currency != m.currency {
			return Money{}, Money{}, ErrCurrencyMismatch
		}
		feeAmount = fee.Amount
	} else {
		// Percentage fee
		amount := m.amount * fee.Rate / 10000
		if fee.Rate%10000 != 0 {
			remainder := (m.amount * fee.Rate) % 10000
			amount = applyRounding(amount, remainder, 10000, fee.Rounding)
		}
		feeAmount = Money{amount: amount, currency: m.currency}
	}

	switch fee.Type {
	case TaxExclusive:
		total, err := m.Add(feeAmount)
		return total, feeAmount, err
	case TaxInclusive:
		base, err := m.Sub(feeAmount)
		return base, feeAmount, err
	}

	return Money{}, Money{}, ErrInvalidAmount
}

// Split divides money into n equal parts with remainder handling
func (m Money) Split(n int) ([]Money, error) {
	if n <= 0 {
		return nil, ErrInvalidAmount
	}

	result := make([]Money, n)
	perPart := m.amount / int64(n)
	remainder := m.amount % int64(n)

	for i := 0; i < n; i++ {
		result[i] = Money{amount: perPart, currency: m.currency}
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

// Allocate distributes money according to ratios
func (m Money) Allocate(ratios []int64) ([]Money, error) {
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
	allocated := int64(0)

	for i, ratio := range ratios {
		amount := (m.amount * ratio) / total
		result[i] = Money{amount: amount, currency: m.currency}
		allocated += amount
	}

	// Distribute remainder to maintain total
	remainder := m.amount - allocated
	for i := 0; remainder != 0 && i < len(result); i++ {
		if remainder > 0 {
			result[i].amount++
			remainder--
		} else {
			result[i].amount--
			remainder++
		}
	}

	return result, nil
}
