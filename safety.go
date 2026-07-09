package money

import (
	"math"
	"math/big"
	"strings"
)

const maxCurrencyDecimals int8 = 18

func normalizeCurrencyCodeStrict(code string) (string, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(code) < 3 || len(code) > 12 {
		return "", ErrInvalidCurrency
	}
	for i, r := range code {
		if r >= 'A' && r <= 'Z' {
			continue
		}
		if i > 0 && r >= '0' && r <= '9' {
			continue
		}
		return "", ErrInvalidCurrency
	}
	return code, nil
}

func validateDecimals(decimals int8) error {
	if decimals < 0 || decimals > maxCurrencyDecimals {
		return ErrInvalidCurrency
	}
	return nil
}

func safePow10(n int8) (int64, error) {
	if err := validateDecimals(n); err != nil {
		return 0, err
	}
	p := int64(1)
	for i := int8(0); i < n; i++ {
		if p > maxInt64/10 {
			return 0, ErrOverflow
		}
		p *= 10
	}
	return p, nil
}

func mustPow10(n int8) int64 {
	p, err := safePow10(n)
	if err != nil {
		panic(err)
	}
	return p
}

func sameCurrency(a, b Currency) bool {
	return a.Code != "" && a.Code == b.Code && a.Decimals == b.Decimals
}

func checkedMoney(amount int64, currency Currency) (Money, error) {
	if err := validateCurrency(currency); err != nil {
		return Money{}, err
	}
	return Money{amount: amount, currency: currency}, nil
}

func validateCurrency(c Currency) error {
	code, err := normalizeCurrencyCodeStrict(c.Code)
	if err != nil || code != c.Code {
		return ErrInvalidCurrency
	}
	return validateDecimals(c.Decimals)
}

func safeAbs64(v int64) (int64, error) {
	if v == minInt64 {
		return 0, ErrOverflow
	}
	if v < 0 {
		return -v, nil
	}
	return v, nil
}

func checkedNeg64(v int64) (int64, error) {
	if v == minInt64 {
		return 0, ErrOverflow
	}
	return -v, nil
}

func checkedDivRound(dividend, divisor int64, mode RoundingMode) (int64, error) {
	if divisor == 0 {
		return 0, ErrDivisionByZero
	}
	q := dividend / divisor
	r := dividend % divisor
	return checkedApplyRounding(q, r, divisor, mode)
}

func checkedApplyRounding(q, r, divisor int64, mode RoundingMode) (int64, error) {
	if r == 0 {
		return q, nil
	}
	inc := int64(0)
	absR, err := safeAbs64(r)
	if err != nil {
		return 0, err
	}
	absD, err := safeAbs64(divisor)
	if err != nil {
		return 0, err
	}
	if absD == 0 {
		return 0, ErrDivisionByZero
	}
	negative := (r < 0) != (divisor < 0)
	sign := int64(1)
	if negative {
		sign = -1
	}

	switch mode {
	case UP:
		inc = sign
	case DOWN, TRUNC:
		inc = 0
	case HALF_UP:
		if absR > absD/2 || (absD%2 == 0 && absR == absD/2) || (absD%2 == 1 && absR*2 > absD) {
			inc = sign
		}
	case HALF_DOWN:
		if absR > absD/2 && !(absD%2 == 0 && absR == absD/2) || (absD%2 == 1 && absR*2 > absD) {
			inc = sign
		}
	case HALF_EVEN:
		cmp := compareTwiceAbs(absR, absD)
		if cmp > 0 || (cmp == 0 && q%2 != 0) {
			inc = sign
		}
	default:
		return q, nil
	}
	if inc == 0 {
		return q, nil
	}
	if overflowAdd(q, inc) {
		return 0, ErrOverflow
	}
	return q + inc, nil
}

func compareTwiceAbs(absR, absD int64) int {
	// Avoid absR*2 overflow.
	if absR > maxInt64/2 {
		br := new(big.Int).SetInt64(absR)
		br.Lsh(br, 1)
		bd := new(big.Int).SetInt64(absD)
		return br.Cmp(bd)
	}
	t := absR * 2
	if t < absD {
		return -1
	}
	if t > absD {
		return 1
	}
	return 0
}

func mulDivRound(a, b, divisor int64, mode RoundingMode) (int64, error) {
	if divisor == 0 {
		return 0, ErrDivisionByZero
	}
	if !overflowMul(a, b) {
		return checkedDivRound(a*b, divisor, mode)
	}
	return mulDivRoundBig([]int64{a, b}, []int64{divisor}, mode)
}

func mulDivRoundMany(nums []int64, dens []int64, mode RoundingMode) (int64, error) {
	num := int64(1)
	for _, v := range nums {
		if overflowMul(num, v) {
			return mulDivRoundBig(nums, dens, mode)
		}
		num *= v
	}
	den := int64(1)
	for _, v := range dens {
		if v == 0 {
			return 0, ErrDivisionByZero
		}
		if overflowMul(den, v) {
			return mulDivRoundBig(nums, dens, mode)
		}
		den *= v
	}
	return checkedDivRound(num, den, mode)
}

func mulDivRoundBig(nums []int64, dens []int64, mode RoundingMode) (int64, error) {
	var n big.Int
	n.SetInt64(1)
	for _, v := range nums {
		var x big.Int
		x.SetInt64(v)
		n.Mul(&n, &x)
	}
	var d big.Int
	d.SetInt64(1)
	for _, v := range dens {
		if v == 0 {
			return 0, ErrDivisionByZero
		}
		var x big.Int
		x.SetInt64(v)
		d.Mul(&d, &x)
	}
	if d.Sign() == 0 {
		return 0, ErrDivisionByZero
	}

	var q, r big.Int
	q.QuoRem(&n, &d, &r)
	if r.Sign() != 0 {
		applyBigRounding(&q, &r, &d, mode)
	}
	if !q.IsInt64() {
		return 0, ErrOverflow
	}
	return q.Int64(), nil
}

func applyBigRounding(q, r, d *big.Int, mode RoundingMode) {
	if r.Sign() == 0 {
		return
	}
	var absR, absD big.Int
	absR.Abs(r)
	absD.Abs(d)
	negative := (r.Sign() < 0) != (d.Sign() < 0)
	inc := int64(0)
	twiceR := new(big.Int).Lsh(&absR, 1)
	cmp := twiceR.Cmp(&absD)
	sign := int64(1)
	if negative {
		sign = -1
	}
	switch mode {
	case UP:
		inc = sign
	case DOWN, TRUNC:
		inc = 0
	case HALF_UP:
		if cmp >= 0 {
			inc = sign
		}
	case HALF_DOWN:
		if cmp > 0 {
			inc = sign
		}
	case HALF_EVEN:
		if cmp > 0 || (cmp == 0 && q.Bit(0) == 1) {
			inc = sign
		}
	}
	if inc != 0 {
		q.Add(q, big.NewInt(inc))
	}
}

func roundFloatChecked(f float64, mode RoundingMode) (int64, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) || f > float64(maxInt64) || f < float64(minInt64) {
		return 0, ErrInvalidAmount
	}
	return roundFloat(f, mode), nil
}
