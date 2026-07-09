package money

import "math"

// RoundingMode defines how to round monetary values
type RoundingMode int8

const (
	HALF_UP   RoundingMode = iota // nearest, ties away from zero
	HALF_DOWN                     // nearest, ties toward zero
	HALF_EVEN                     // nearest, ties to even (banker's rounding)
	UP                            // ceiling: toward +infinity
	DOWN                          // floor: toward -infinity
	TRUNC                         // toward zero
	CEILING   = UP
	FLOOR     = DOWN
)

func applyRounding(quotient, remainder, divisor int64, mode RoundingMode) int64 {
	if remainder == 0 {
		return quotient
	}

	absRemainder := remainder
	if absRemainder < 0 {
		absRemainder = -absRemainder
	}
	absDivisor := divisor
	if absDivisor < 0 {
		absDivisor = -absDivisor
	}

	switch mode {
	case UP:
		if remainder > 0 {
			return quotient + 1
		}
		return quotient
	case DOWN:
		if remainder < 0 {
			return quotient - 1
		}
		return quotient
	case TRUNC:
		return quotient
	case HALF_UP:
		if absRemainder*2 >= absDivisor {
			if remainder > 0 {
				return quotient + 1
			}
			return quotient - 1
		}
		return quotient
	case HALF_DOWN:
		if absRemainder*2 > absDivisor {
			if remainder > 0 {
				return quotient + 1
			}
			return quotient - 1
		}
		return quotient
	case HALF_EVEN:
		if absRemainder*2 == absDivisor {
			if quotient%2 != 0 {
				if remainder > 0 {
					return quotient + 1
				}
				return quotient - 1
			}
		} else if absRemainder*2 > absDivisor {
			if remainder > 0 {
				return quotient + 1
			}
			return quotient - 1
		}
		return quotient
	default:
		return quotient
	}
}

func roundFloat(f float64, mode RoundingMode) int64 {
	switch mode {
	case UP:
		return int64(math.Ceil(f))
	case DOWN:
		return int64(math.Floor(f))
	case TRUNC:
		return int64(f)
	case HALF_UP:
		if f >= 0 {
			return int64(f + 0.5)
		}
		return int64(f - 0.5)
	case HALF_DOWN:
		if f >= 0 {
			return int64(f + 0.49999999999999994)
		}
		return int64(f - 0.49999999999999994)
	case HALF_EVEN:
		return int64(math.RoundToEven(f))
	default:
		return int64(f + 0.5)
	}
}
