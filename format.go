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

// Locale represents a type-safe locale identifier
type Locale string

// Pre-defined locales for type safety
const (
	// Americas
	LocaleEnUS Locale = "en_US" // United States
	LocaleEnCA Locale = "en_CA" // Canada (English)
	LocaleFrCA Locale = "fr_CA" // Canada (French)
	LocaleEsMX Locale = "es_MX" // Mexico
	LocalePtBR Locale = "pt_BR" // Brazil
	LocaleEsAR Locale = "es_AR" // Argentina
	LocaleEsCL Locale = "es_CL" // Chile
	LocaleEsCO Locale = "es_CO" // Colombia

	// Europe
	LocaleEnGB Locale = "en_GB" // United Kingdom
	LocaleDeDE Locale = "de_DE" // Germany
	LocaleFrFR Locale = "fr_FR" // France
	LocaleEsES Locale = "es_ES" // Spain
	LocaleItIT Locale = "it_IT" // Italy
	LocaleNlNL Locale = "nl_NL" // Netherlands
	LocaleSvSE Locale = "sv_SE" // Sweden
	LocaleNoNO Locale = "no_NO" // Norway
	LocaleDaDK Locale = "da_DK" // Denmark
	LocaleFiFI Locale = "fi_FI" // Finland
	LocalePlPL Locale = "pl_PL" // Poland
	LocaleRuRU Locale = "ru_RU" // Russia
	LocaleTrTR Locale = "tr_TR" // Turkey
	LocaleDeCH Locale = "de_CH" // Switzerland (German)
	LocaleFrCH Locale = "fr_CH" // Switzerland (French)
	LocaleItCH Locale = "it_CH" // Switzerland (Italian)

	// Asia Pacific
	LocaleJaJP  Locale = "ja_JP"  // Japan
	LocaleZhCN  Locale = "zh_CN"  // China
	LocaleZhHK  Locale = "zh_HK"  // Hong Kong
	LocaleZhTW  Locale = "zh_TW"  // Taiwan
	LocaleKoKR  Locale = "ko_KR"  // South Korea
	LocaleHiIN  Locale = "hi_IN"  // India
	LocaleMsMY  Locale = "ms_MY"  // Malaysia
	LocaleNeNP  Locale = "ne_NP"  // Nepal
	LocaleThTH  Locale = "th_TH"  // Thailand
	LocaleIdID  Locale = "id_ID"  // Indonesia
	LocaleViVN  Locale = "vi_VN"  // Vietnam
	LocaleFilPH Locale = "fil_PH" // Philippines
	LocaleEnSG  Locale = "en_SG"  // Singapore
	LocaleEnAU  Locale = "en_AU"  // Australia
	LocaleEnNZ  Locale = "en_NZ"  // New Zealand

	// Middle East & Africa
	LocaleArSA Locale = "ar_SA" // Saudi Arabia
	LocaleArAE Locale = "ar_AE" // UAE
	LocaleHeIL Locale = "he_IL" // Israel
	LocaleEnZA Locale = "en_ZA" // South Africa
)

var localeFormats = map[Locale]FormatOptions{
	// Americas
	LocaleEnUS: {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	LocaleEnCA: {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	LocaleFrCA: {ShowSymbol: true, GroupSep: " ", DecimalSep: ",", SymbolFirst: false, SpaceAfterSym: true},
	LocaleEsMX: {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	LocalePtBR: {ShowSymbol: true, GroupSep: ".", DecimalSep: ",", SymbolFirst: true, SpaceAfterSym: true},
	LocaleEsAR: {ShowSymbol: true, GroupSep: ".", DecimalSep: ",", SymbolFirst: true, SpaceAfterSym: true},
	LocaleEsCL: {ShowSymbol: true, GroupSep: ".", DecimalSep: ",", SymbolFirst: true, SpaceAfterSym: false},
	LocaleEsCO: {ShowSymbol: true, GroupSep: ".", DecimalSep: ",", SymbolFirst: true, SpaceAfterSym: true},

	// Europe
	LocaleEnGB: {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	LocaleDeDE: {ShowSymbol: true, GroupSep: ".", DecimalSep: ",", SymbolFirst: false, SpaceAfterSym: true},
	LocaleFrFR: {ShowSymbol: true, GroupSep: " ", DecimalSep: ",", SymbolFirst: false, SpaceAfterSym: true},
	LocaleEsES: {ShowSymbol: true, GroupSep: ".", DecimalSep: ",", SymbolFirst: false, SpaceAfterSym: true},
	LocaleItIT: {ShowSymbol: true, GroupSep: ".", DecimalSep: ",", SymbolFirst: false, SpaceAfterSym: true},
	LocaleNlNL: {ShowSymbol: true, GroupSep: ".", DecimalSep: ",", SymbolFirst: true, SpaceAfterSym: true},
	LocaleSvSE: {ShowSymbol: true, GroupSep: " ", DecimalSep: ",", SymbolFirst: false, SpaceAfterSym: true},
	LocaleNoNO: {ShowSymbol: true, GroupSep: " ", DecimalSep: ",", SymbolFirst: true, SpaceAfterSym: true},
	LocaleDaDK: {ShowSymbol: true, GroupSep: ".", DecimalSep: ",", SymbolFirst: false, SpaceAfterSym: true},
	LocaleFiFI: {ShowSymbol: true, GroupSep: " ", DecimalSep: ",", SymbolFirst: false, SpaceAfterSym: true},
	LocalePlPL: {ShowSymbol: true, GroupSep: " ", DecimalSep: ",", SymbolFirst: false, SpaceAfterSym: true},
	LocaleRuRU: {ShowSymbol: true, GroupSep: " ", DecimalSep: ",", SymbolFirst: false, SpaceAfterSym: true},
	LocaleTrTR: {ShowSymbol: true, GroupSep: ".", DecimalSep: ",", SymbolFirst: true, SpaceAfterSym: false},
	LocaleDeCH: {ShowSymbol: true, GroupSep: "'", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: true},
	LocaleFrCH: {ShowSymbol: true, GroupSep: "'", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: true},
	LocaleItCH: {ShowSymbol: true, GroupSep: "'", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: true},

	// Asia Pacific
	LocaleJaJP:  {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	LocaleZhCN:  {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	LocaleZhHK:  {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	LocaleZhTW:  {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	LocaleKoKR:  {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	LocaleHiIN:  {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	LocaleMsMY:  {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	LocaleNeNP:  {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: true},
	LocaleThTH:  {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	LocaleIdID:  {ShowSymbol: true, GroupSep: ".", DecimalSep: ",", SymbolFirst: true, SpaceAfterSym: false},
	LocaleViVN:  {ShowSymbol: true, GroupSep: ".", DecimalSep: ",", SymbolFirst: false, SpaceAfterSym: true},
	LocaleFilPH: {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	LocaleEnSG:  {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	LocaleEnAU:  {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
	LocaleEnNZ:  {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},

	// Middle East & Africa
	LocaleArSA: {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: false, SpaceAfterSym: true},
	LocaleArAE: {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: false, SpaceAfterSym: true},
	LocaleHeIL: {ShowSymbol: true, GroupSep: ",", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: true},
	LocaleEnZA: {ShowSymbol: true, GroupSep: " ", DecimalSep: ".", SymbolFirst: true, SpaceAfterSym: false},
}

// FormatOption is a functional option for formatting money
type FormatOption func(*formatConfig)

// formatConfig holds the configuration for formatting
type formatConfig struct {
	locale       *Locale
	showSymbol   bool
	showGroupSep bool
}

// WithLocale sets the locale for formatting
func WithLocale(locale Locale) FormatOption {
	return func(c *formatConfig) {
		c.locale = &locale
	}
}

// WithoutSymbol disables the currency symbol in the output
func WithoutSymbol() FormatOption {
	return func(c *formatConfig) {
		c.showSymbol = false
	}
}

// WithoutComma disables group separators (commas) in the output
func WithoutComma() FormatOption {
	return func(c *formatConfig) {
		c.showGroupSep = false
	}
}

// Format returns formatted money string with optional functional options.
// Usage:
//
//	m.Format() - uses currency's default locale with symbol and grouping
//	m.Format(WithLocale(LocaleEnUS)) - uses specified locale
//	m.Format(WithLocale(LocaleEnUS), WithoutSymbol()) - no symbol
//	m.Format(WithLocale(LocaleEnUS), WithoutComma()) - no grouping
//	m.Format(WithoutSymbol(), WithoutComma()) - no symbol or grouping with default locale
func (m Money) Format(opts ...FormatOption) string {
	// Default configuration
	cfg := &formatConfig{
		locale:       nil, // will be set to default if not provided
		showSymbol:   true,
		showGroupSep: true,
	}

	// Apply options
	for _, opt := range opts {
		opt(cfg)
	}

	// Determine locale
	var locale Locale
	if cfg.locale != nil {
		locale = *cfg.locale
	} else {
		locale = m.getDefaultLocale()
	}

	// Get format options for locale
	fmtOpts, ok := localeFormats[locale]
	if !ok {
		fmtOpts = localeFormats[LocaleEnUS]
	}

	// Apply configuration
	fmtOpts.ShowSymbol = cfg.showSymbol
	if !cfg.showGroupSep {
		fmtOpts.GroupSep = ""
	}

	return m.FormatWith(fmtOpts)
}

// getDefaultLocale returns a sensible default locale based on currency
func (m Money) getDefaultLocale() Locale {
	// Map common currencies to their typical locales
	switch m.currency.Code {
	case "USD":
		return LocaleEnUS
	case "EUR":
		return LocaleDeDE
	case "GBP":
		return LocaleEnGB
	case "JPY":
		return LocaleJaJP
	case "CNY", "RMB":
		return LocaleZhCN
	case "INR":
		return LocaleHiIN
	case "MYR":
		return LocaleMsMY
	case "NPR":
		return LocaleNeNP
	case "CAD":
		return LocaleEnCA
	case "AUD":
		return LocaleEnAU
	case "CHF":
		return LocaleDeCH
	case "SEK":
		return LocaleSvSE
	case "NOK":
		return LocaleNoNO
	case "DKK":
		return LocaleDaDK
	case "PLN":
		return LocalePlPL
	case "RUB":
		return LocaleRuRU
	case "TRY":
		return LocaleTrTR
	case "BRL":
		return LocalePtBR
	case "MXN":
		return LocaleEsMX
	case "ARS":
		return LocaleEsAR
	case "KRW":
		return LocaleKoKR
	case "THB":
		return LocaleThTH
	case "IDR":
		return LocaleIdID
	case "VND":
		return LocaleViVN
	case "PHP":
		return LocaleFilPH
	case "SGD":
		return LocaleEnSG
	case "NZD":
		return LocaleEnNZ
	case "SAR":
		return LocaleArSA
	case "AED":
		return LocaleArAE
	case "ILS":
		return LocaleHeIL
	case "ZAR":
		return LocaleEnZA
	default:
		return LocaleEnUS
	}
}

// FormatWith returns formatted money string with custom options
func (m Money) FormatWith(opts FormatOptions) string {
	var buf strings.Builder
	buf.Grow(32)

	isNeg := m.amount < 0
	amount := uint64(m.amount)
	if isNeg {
		amount = uint64(-(m.amount + 1)) + 1
	}

	// Format number
	pow := uint64(pow10(m.currency.Decimals))
	whole := amount / pow
	frac := amount % pow

	wholeStr := formatUnsignedWithGroups(whole, opts.GroupSep)

	var numStr string
	if m.currency.Decimals > 0 {
		fracStr := strconv.FormatUint(frac, 10)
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
func formatUnsignedWithGroups(n uint64, sep string) string {
	if n == 0 {
		return "0"
	}
	str := strconv.FormatUint(n, 10)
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
