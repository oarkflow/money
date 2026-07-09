package money

import "sync"

var loadOnce sync.Once

func LoadISO4217() {
	loadOnce.Do(func() {
		for _, c := range iso4217 {
			RegisterCurrency(c.Code, c.Decimals)
		}
	})
}

func round(dividend, divisor int64, mode RoundingMode) int64 {
	q := dividend / divisor
	r := dividend % divisor

	if r == 0 {
		return q
	}

	switch mode {
	case DOWN:
		if (dividend < 0) != (divisor < 0) {
			return q - 1
		}
		return q

	case HALF_UP:
		if abs64(r)*2 >= abs64(divisor) {
			return q + sign(dividend, divisor)
		}
		return q

	case HALF_EVEN:
		if abs64(r)*2 > abs64(divisor) {
			return q + sign(dividend, divisor)
		}
		if abs64(r)*2 < abs64(divisor) {
			return q
		}
		// exactly half → even
		if q%2 != 0 {
			return q + sign(dividend, divisor)
		}
		return q
	default:
		return q
	}
}

func sign(a, b int64) int64 {
	if (a < 0) != (b < 0) {
		return -1
	}
	return 1
}

func abs64(v int64) int64 {
	x, err := safeAbs64(v)
	if err != nil {
		panic(err)
	}
	return x
}

// SliceWriter allows reuse of caller-provided buffers
type SliceWriter[T any] struct {
	buf []T
	n   int
}

func NewSliceWriter[T any](buf []T) *SliceWriter[T] {
	return &SliceWriter[T]{buf: buf}
}

func (w *SliceWriter[T]) Write(v T) bool {
	if w.n >= len(w.buf) {
		return false
	}
	w.buf[w.n] = v
	w.n++
	return true
}

func (w *SliceWriter[T]) Slice() []T {
	return w.buf[:w.n]
}

// TaxRate in BASIS POINTS (1% = 100)
type TaxRate int64

// AddTaxExclusive: price + tax
func AddTaxExclusive(net Money, rate TaxRate, mode RoundingMode) (tax Money, gross Money, err error) {
	if rate < 0 {
		return Money{}, Money{}, ErrInvalidAmount
	}
	tax, err = net.PercentBPS(int64(rate), mode)
	if err != nil {
		return Money{}, Money{}, err
	}
	gross, err = net.Add(tax)
	return tax, gross, err
}

// RemoveTaxInclusive: gross → net + tax
func RemoveTaxInclusive(gross Money, rate TaxRate, mode RoundingMode) (net Money, tax Money, err error) {
	if rate < 0 {
		return Money{}, Money{}, ErrInvalidAmount
	}
	divisor := int64(10000 + rate)
	if divisor <= 0 {
		return Money{}, Money{}, ErrInvalidAmount
	}
	netAmt, err := mulDivRound(gross.amount, 10000, divisor, mode)
	if err != nil {
		return Money{}, Money{}, err
	}
	net = Money{amount: netAmt, currency: gross.currency}
	tax, err = gross.Sub(net)
	return net, tax, err
}

func ConvertFXBulk(
	in []Money,
	out []Money,
	r FXRate,
	mode RoundingMode,
) (n int, err error) {

	if len(out) < len(in) {
		return 0, ErrInvalidAmount
	}

	for i := range in {
		out[i], err = ConvertFX(in[i], r, mode)
		if err != nil {
			return i, err
		}
	}
	return len(in), nil
}

const maxVATSteps = 8

type VATStep struct {
	Rate    TaxRate
	Cascade bool // when true, apply over running gross
}

type VATGroup struct {
	steps [maxVATSteps]VATStep
	n     uint8
}

func VATGroupFromSteps(steps ...VATStep) (VATGroup, error) {
	var g VATGroup
	for _, step := range steps {
		if err := g.Append(step); err != nil {
			return VATGroup{}, err
		}
	}
	return g, nil
}

func (g *VATGroup) Append(step VATStep) error {
	if g.n >= maxVATSteps {
		return ErrTooManyTaxSteps
	}
	g.steps[g.n] = step
	g.n++
	return nil
}

func (g VATGroup) Len() int { return int(g.n) }

func (g VATGroup) Apply(
	net Money,
	mode RoundingMode,
	trace *SliceWriter[Money],
) (Money, error) {
	grossMinor := net.amount
	baseMinor := net.amount
	currency := net.currency
	for idx := uint8(0); idx < g.n; idx++ {
		step := g.steps[idx]
		applyBase := baseMinor
		if step.Cascade {
			applyBase = grossMinor
		}
		if step.Rate < 0 {
			return Money{}, ErrInvalidAmount
		}
		taxMinor, err := mulDivRound(applyBase, int64(step.Rate), 10000, mode)
		if err != nil {
			return Money{}, err
		}
		if trace != nil {
			if !trace.Write(Money{amount: taxMinor, currency: currency}) {
				return Money{}, ErrInvalidAmount
			}
		}
		if overflowAdd(grossMinor, taxMinor) {
			return Money{}, ErrOverflow
		}
		grossMinor += taxMinor
	}
	return Money{amount: grossMinor, currency: currency}, nil
}

type FXTriangle struct {
	LegAB  FXRate
	LegBC  FXRate
	Direct FXRate
}

func NewFXTriangle(ab, bc FXRate) (FXTriangle, error) {
	direct, err := composeFX(ab, bc)
	if err != nil {
		return FXTriangle{}, err
	}
	return FXTriangle{LegAB: ab, LegBC: bc, Direct: direct}, nil
}

func (t FXTriangle) Convert(m Money, mode RoundingMode) (Money, error) {
	if !sameCurrency(m.currency, t.LegAB.From) {
		return Money{}, ErrInvalidFXPath
	}
	leg, err := ConvertFX(m, t.LegAB, mode)
	if err != nil {
		return Money{}, err
	}
	return ConvertFX(leg, t.LegBC, mode)
}

func TriangulateFX(
	m Money,
	ab FXRate,
	bc FXRate,
	mode RoundingMode,
) (Money, error) {
	t, err := NewFXTriangle(ab, bc)
	if err != nil {
		return Money{}, err
	}
	return t.Convert(m, mode)
}

func composeFX(a, b FXRate) (FXRate, error) {
	if !sameCurrency(a.To, b.From) {
		return FXRate{}, ErrInvalidFXPath
	}
	if a.Rate <= 0 || b.Rate <= 0 {
		return FXRate{}, ErrInvalidAmount
	}
	raw, err := mulDivRoundMany([]int64{a.Rate, b.Rate}, []int64{1}, TRUNC)
	if err != nil {
		return FXRate{}, err
	}
	precision := a.Precision + b.Precision
	normRate, normPrecision := normalizeFixed(raw, precision)
	for normPrecision > maxCurrencyDecimals && normRate%10 == 0 {
		normRate /= 10
		normPrecision--
	}
	if validateDecimals(normPrecision) != nil {
		return FXRate{}, ErrOverflow
	}
	return FXRate{From: a.From, To: b.To, Rate: normRate, Precision: normPrecision}, nil
}

func normalizeFixed(rate int64, precision int8) (int64, int8) {
	for precision > 0 && rate%10 == 0 {
		rate /= 10
		precision--
	}
	return rate, precision
}
