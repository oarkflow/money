package money

import (
	"strconv"
	"strings"
)

// FormatOptions controls money display formatting
type FormatOptions struct {
	ShowSymbol    bool
	ShowCode      bool
	UseAccounting bool // Show negative as (123.45)
	GroupSep      string
	DecimalSep    string
	SymbolFirst   bool
	SpaceAfterSym bool
}

var localeFormats = map[string]FormatOptions{
	"en_US": {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	"en_GB": {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	"de_DE": {ShowSymbol: true, GroupSep: ".", DecimalSep: ",", SymbolFirst: false, SpaceAfterSym: true},
	"fr_FR": {ShowSymbol: true, GroupSep: " ", DecimalSep: ",", SymbolFirst: false, SpaceAfterSym: true},
	"ja_JP": {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	"zh_CN": {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
}

// Format returns formatted money string for locale
func (m Money) Format(locale string) string {
	opts, ok := localeFormats[locale]
	if !ok {
		opts = localeFormats["en_US"]
	}
	return m.FormatWith(opts)
}

// FormatWith returns formatted money string with custom options
func (m Money) FormatWith(opts FormatOptions) string {
	var buf strings.Builder
	buf.Grow(32)

	isNeg := m.amount < 0
	amount := m.amount
	if isNeg {
		amount = -amount
	}

	// Format number
	whole := amount / pow10(m.currency.Decimals)
	frac := amount % pow10(m.currency.Decimals)

	wholeStr := formatWithGroups(whole, opts.GroupSep)

	var numStr string
	if m.currency.Decimals > 0 {
		fracStr := strconv.FormatInt(frac, 10)
		for len(fracStr) < int(m.currency.Decimals) {
			fracStr = "0" + fracStr
		}
		numStr = wholeStr + opts.DecimalSep + fracStr
	} else {
		numStr = wholeStr
	}

	// Handle negative formatting
	if isNeg && opts.UseAccounting {
		buf.WriteByte('(')
	} else if isNeg {
		buf.WriteByte('-')
	}

	// Add symbol/code
	symbol := m.currency.Symbol
	if symbol == "" || opts.ShowCode {
		symbol = m.currency.Code
	}

	if opts.ShowSymbol && opts.SymbolFirst {
		buf.WriteString(symbol)
		if opts.SpaceAfterSym {
			buf.WriteByte(' ')
		}
	}

	buf.WriteString(numStr)

	if opts.ShowSymbol && !opts.SymbolFirst {
		if opts.SpaceAfterSym {
			buf.WriteByte(' ')
		}
		buf.WriteString(symbol)
	}

	if isNeg && opts.UseAccounting {
		buf.WriteByte(')')
	}

	return buf.String()
}

func formatWithGroups(n int64, sep string) string {
	if n == 0 {
		return "0"
	}

	str := strconv.FormatInt(n, 10)
	if len(str) <= 3 || sep == "" {
		return str
	}

	var buf strings.Builder
	buf.Grow(len(str) + len(str)/3)

	for i, r := range str {
		if i > 0 && (len(str)-i)%3 == 0 {
			buf.WriteString(sep)
		}
		buf.WriteRune(r)
	}
	return buf.String()
}

// String returns default string representation
func (m Money) String() string {
	if m.currency.Symbol != "" {
		return m.FormatWith(FormatOptions{
			ShowSymbol:  true,
			SymbolFirst: true,
			DecimalSep:  ".",
		})
	}
	return m.FormatWith(FormatOptions{
		ShowCode:   true,
		DecimalSep: ".",
	})
}
