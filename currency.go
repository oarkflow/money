package money

import (
	"strings"
	"sync"
)

// Pre-defined type-safe currency constants for all major currencies
var (
	// Americas
	USD Currency // United States Dollar
	CAD Currency // Canadian Dollar
	MXN Currency // Mexican Peso
	BRL Currency // Brazilian Real
	ARS Currency // Argentine Peso
	CLP Currency // Chilean Peso
	COP Currency // Colombian Peso
	PEN Currency // Peruvian Sol
	VES Currency // Venezuelan Bolívar

	// Europe
	EUR Currency // Euro
	GBP Currency // British Pound
	CHF Currency // Swiss Franc
	SEK Currency // Swedish Krona
	NOK Currency // Norwegian Krone
	DKK Currency // Danish Krone
	PLN Currency // Polish Złoty
	CZK Currency // Czech Koruna
	HUF Currency // Hungarian Forint
	RON Currency // Romanian Leu
	BGN Currency // Bulgarian Lev
	HRK Currency // Croatian Kuna
	RUB Currency // Russian Ruble
	UAH Currency // Ukrainian Hryvnia
	TRY Currency // Turkish Lira
	ISK Currency // Icelandic Króna

	// Asia Pacific
	JPY Currency // Japanese Yen
	CNY Currency // Chinese Yuan
	KRW Currency // South Korean Won
	INR Currency // Indian Rupee
	IDR Currency // Indonesian Rupiah
	MYR Currency // Malaysian Ringgit
	SGD Currency // Singapore Dollar
	THB Currency // Thai Baht
	PHP Currency // Philippine Peso
	VND Currency // Vietnamese Dong
	TWD Currency // Taiwan Dollar
	HKD Currency // Hong Kong Dollar
	PKR Currency // Pakistani Rupee
	BDT Currency // Bangladeshi Taka
	LKR Currency // Sri Lankan Rupee
	NPR Currency // Nepali Rupee
	MMK Currency // Myanmar Kyat
	KHR Currency // Cambodian Riel
	LAK Currency // Lao Kip
	AUD Currency // Australian Dollar
	NZD Currency // New Zealand Dollar

	// Middle East
	SAR Currency // Saudi Riyal
	AED Currency // UAE Dirham
	ILS Currency // Israeli Shekel
	QAR Currency // Qatari Riyal
	KWD Currency // Kuwaiti Dinar
	BHD Currency // Bahraini Dinar
	OMR Currency // Omani Rial
	JOD Currency // Jordanian Dinar
	LBP Currency // Lebanese Pound
	EGP Currency // Egyptian Pound
	IQD Currency // Iraqi Dinar
	IRR Currency // Iranian Rial

	// Africa
	ZAR Currency // South African Rand
	NGN Currency // Nigerian Naira
	KES Currency // Kenyan Shilling
	GHS Currency // Ghanaian Cedi
	UGX Currency // Ugandan Shilling
	TZS Currency // Tanzanian Shilling
	MAD Currency // Moroccan Dirham
	ETB Currency // Ethiopian Birr
	DZD Currency // Algerian Dinar
	AOA Currency // Angolan Kwanza
	XOF Currency // West African CFA Franc
	XAF Currency // Central African CFA Franc

	// Cryptocurrencies
	BTC Currency // Bitcoin
	ETH Currency // Ethereum
)

type isoCurrency struct {
	Code        string
	Decimals    int8
	Symbol      string
	CountryCode string
}

var (
	isoMu  sync.RWMutex
	isoMap = make(map[string]isoCurrency)
	inited bool
)

func init() {
	isoMu.Lock()
	defer isoMu.Unlock()

	if inited {
		return
	}

	for _, iso := range iso4217 {
		isoMap[iso.Code] = iso
		RegisterCurrencyFull(iso.Code, iso.Symbol, iso.Code, iso.Decimals)
	}
	inited = true

	// Initialize typed currency constants
	initTypedCurrencies()
}

// initTypedCurrencies initializes all the typed currency constants
func initTypedCurrencies() {
	// Americas
	USD = MustCurrency("USD")
	CAD = MustCurrency("CAD")
	MXN = MustCurrency("MXN")
	BRL = MustCurrency("BRL")
	ARS = MustCurrency("ARS")
	CLP = MustCurrency("CLP")
	COP = MustCurrency("COP")
	PEN = MustCurrency("PEN")
	VES = MustCurrency("VES")

	// Europe
	EUR = MustCurrency("EUR")
	GBP = MustCurrency("GBP")
	CHF = MustCurrency("CHF")
	SEK = MustCurrency("SEK")
	NOK = MustCurrency("NOK")
	DKK = MustCurrency("DKK")
	PLN = MustCurrency("PLN")
	CZK = MustCurrency("CZK")
	HUF = MustCurrency("HUF")
	RON = MustCurrency("RON")
	BGN = MustCurrency("BGN")
	HRK = MustCurrency("HRK")
	RUB = MustCurrency("RUB")
	UAH = MustCurrency("UAH")
	TRY = MustCurrency("TRY")
	ISK = MustCurrency("ISK")

	// Asia Pacific
	JPY = MustCurrency("JPY")
	CNY = MustCurrency("CNY")
	KRW = MustCurrency("KRW")
	INR = MustCurrency("INR")
	IDR = MustCurrency("IDR")
	MYR = MustCurrency("MYR")
	SGD = MustCurrency("SGD")
	THB = MustCurrency("THB")
	PHP = MustCurrency("PHP")
	VND = MustCurrency("VND")
	TWD = MustCurrency("TWD")
	HKD = MustCurrency("HKD")
	PKR = MustCurrency("PKR")
	BDT = MustCurrency("BDT")
	LKR = MustCurrency("LKR")
	NPR = MustCurrency("NPR")
	MMK = MustCurrency("MMK")
	KHR = MustCurrency("KHR")
	LAK = MustCurrency("LAK")
	AUD = MustCurrency("AUD")
	NZD = MustCurrency("NZD")

	// Middle East
	SAR = MustCurrency("SAR")
	AED = MustCurrency("AED")
	ILS = MustCurrency("ILS")
	QAR = MustCurrency("QAR")
	KWD = MustCurrency("KWD")
	BHD = MustCurrency("BHD")
	OMR = MustCurrency("OMR")
	JOD = MustCurrency("JOD")
	LBP = MustCurrency("LBP")
	EGP = MustCurrency("EGP")
	IQD = MustCurrency("IQD")
	IRR = MustCurrency("IRR")

	// Africa
	ZAR = MustCurrency("ZAR")
	NGN = MustCurrency("NGN")
	KES = MustCurrency("KES")
	GHS = MustCurrency("GHS")
	UGX = MustCurrency("UGX")
	TZS = MustCurrency("TZS")
	MAD = MustCurrency("MAD")
	ETB = MustCurrency("ETB")
	DZD = MustCurrency("DZD")
	AOA = MustCurrency("AOA")
	XOF = MustCurrency("XOF")
	XAF = MustCurrency("XAF")

	// Cryptocurrencies
	BTC = MustCurrency("BTC")
	ETH = MustCurrency("ETH")
}

// GetISOCurrency returns ISO currency info by 3-letter code
func GetISOCurrency(code string) (isoCurrency, bool) {
	isoMu.RLock()
	defer isoMu.RUnlock()
	iso, ok := isoMap[code]
	return iso, ok
}

// GetISOCurrencyByCountryCode returns ISO currency info by 2-letter country code
func GetISOCurrencyByCountryCode(country string) (isoCurrency, bool) {
	country = strings.ToUpper(country)
	isoMu.RLock()
	defer isoMu.RUnlock()
	for _, iso := range iso4217 {
		if iso.CountryCode == country {
			return iso, true
		}
	}
	return isoCurrency{}, false
}

var iso4217 = []isoCurrency{
	// A
	{"AED", 2, "د.إ", "AE"},
	{"AFN", 2, "؋", "AF"},
	{"ALL", 2, "L", "AL"},
	{"AMD", 2, "֏", "AM"},
	{"ANG", 2, "ƒ", "AN"},
	{"AOA", 2, "Kz", "AO"},
	{"ARS", 2, "$", "AR"},
	{"AUD", 2, "A$", "AU"},
	{"AWG", 2, "ƒ", "AW"},
	{"AZN", 2, "₼", "AZ"},

	// B
	{"BAM", 2, "KM", "BA"},
	{"BBD", 2, "B$", "BB"},
	{"BDT", 2, "৳", "BD"},
	{"BGN", 2, "лв", "BG"},
	{"BHD", 3, ".د.ب", "BH"},
	{"BIF", 0, "Fr", "BI"},
	{"BMD", 2, "BD$", "BM"},
	{"BND", 2, "B$", "BN"},
	{"BOB", 2, "Bs.", "BO"},
	{"BOV", 2, "Bs.", "BO"},
	{"BRL", 2, "R$", "BR"},
	{"BSD", 2, "BS$", "BS"},
	{"BTN", 2, "Nu.", "BT"},
	{"BWP", 2, "P", "BW"},
	{"BYN", 2, "Br", "BY"},
	{"BZD", 2, "BZ$", "BZ"},

	// C
	{"CAD", 2, "C$", "CA"},
	{"CDF", 2, "FC", "CD"},
	{"CHE", 2, "CHE", "CH"},
	{"CHF", 2, "Fr", "CH"},
	{"CHW", 2, "CHW", "CH"},
	{"CLF", 4, "UF", "CL"},
	{"CLP", 0, "$", "CL"},
	{"CNY", 2, "¥", "CN"},
	{"COP", 2, "$", "CO"},
	{"COU", 2, "COU", "CO"},
	{"CRC", 2, "₡", "CR"},
	{"CUC", 2, "$", "CU"},
	{"CUP", 2, "$", "CU"},
	{"CVE", 2, "$", "CV"},
	{"CZK", 2, "Kč", "CZ"},

	// D
	{"DJF", 0, "Fr", "DJ"},
	{"DKK", 2, "kr", "DK"},
	{"DOP", 2, "RD$", "DO"},
	{"DZD", 2, "د.ج", "DZ"},

	// E
	{"EGP", 2, "£", "EG"},
	{"ERN", 2, "Nfk", "ER"},
	{"ETB", 2, "Br", "ET"},
	{"EUR", 2, "€", "EU"},

	// F
	{"FJD", 2, "FJ$", "FJ"},
	{"FKP", 2, "£", "FK"},

	// G
	{"GBP", 2, "£", "GB"},
	{"GEL", 2, "₾", "GE"},
	{"GHS", 2, "₵", "GH"},
	{"GIP", 2, "£", "GI"},
	{"GMD", 2, "D", "GM"},
	{"GNF", 0, "Fr", "GN"},
	{"GTQ", 2, "Q", "GT"},
	{"GYD", 2, "GY$", "GY"},

	// H
	{"HKD", 2, "HK$", "HK"},
	{"HNL", 2, "L", "HN"},
	{"HRK", 2, "kn", "HR"},
	{"HTG", 2, "G", "HT"},
	{"HUF", 2, "Ft", "HU"},

	// I
	{"IDR", 2, "Rp", "ID"},
	{"ILS", 2, "₪", "IL"},
	{"INR", 2, "₹", "IN"},
	{"IQD", 3, "ع.د", "IQ"},
	{"IRR", 2, "﷼", "IR"},
	{"ISK", 0, "kr", "IS"},

	// J
	{"JMD", 2, "J$", "JM"},
	{"JOD", 3, "د.ا", "JO"},
	{"JPY", 0, "¥", "JP"},

	// K
	{"KES", 2, "Sh", "KE"},
	{"KGS", 2, "с", "KG"},
	{"KHR", 2, "៛", "KH"},
	{"KMF", 0, "Fr", "KM"},
	{"KPW", 2, "₩", "KP"},
	{"KRW", 0, "₩", "KR"},
	{"KWD", 3, "د.ك", "KW"},
	{"KYD", 2, "KY$", "KY"},
	{"KZT", 2, "₸", "KZ"},

	// L
	{"LAK", 2, "₭", "LA"},
	{"LBP", 2, "ل.ل", "LB"},
	{"LKR", 2, "Rs", "LK"},
	{"LRD", 2, "L$", "LR"},
	{"LSL", 2, "L", "LS"},
	{"LYD", 3, "ل.د", "LY"},

	// M
	{"MAD", 2, "د.م.", "MA"},
	{"MDL", 2, "L", "MD"},
	{"MGA", 2, "Ar", "MG"},
	{"MKD", 2, "ден", "MK"},
	{"MMK", 2, "K", "MM"},
	{"MNT", 2, "₮", "MN"},
	{"MOP", 2, "P", "MO"},
	{"MRU", 2, "UM", "MR"},
	{"MUR", 2, "Rs", "MU"},
	{"MVR", 2, "ރ.", "MV"},
	{"MWK", 2, "MK", "MW"},
	{"MXN", 2, "MX$", "MX"},
	{"MXV", 2, "MXV", "MX"},
	{"MYR", 2, "RM", "MY"},
	{"MZN", 2, "MT", "MZ"},

	// N
	{"NAD", 2, "N$", "NA"},
	{"NGN", 2, "₦", "NG"},
	{"NIO", 2, "C$", "NI"},
	{"NOK", 2, "kr", "NO"},
	{"NPR", 2, "रु", "NP"},
	{"NZD", 2, "NZ$", "NZ"},

	// O
	{"OMR", 3, "ر.ع.", "OM"},

	// P
	{"PAB", 2, "B/.", "PA"},
	{"PEN", 2, "S/", "PE"},
	{"PGK", 2, "K", "PG"},
	{"PHP", 2, "₱", "PH"},
	{"PKR", 2, "₨", "PK"},
	{"PLN", 2, "zł", "PL"},
	{"PYG", 0, "₲", "PY"},

	// Q
	{"QAR", 2, "ر.ق", "QA"},

	// R
	{"RON", 2, "lei", "RO"},
	{"RSD", 2, "дин", "RS"},
	{"RUB", 2, "₽", "RU"},
	{"RWF", 0, "Fr", "RW"},

	// S
	{"SAR", 2, "ر.س", "SA"},
	{"SBD", 2, "SI$", "SB"},
	{"SCR", 2, "Rs", "SC"},
	{"SDG", 2, "ج.س.", "SD"},
	{"SEK", 2, "kr", "SE"},
	{"SGD", 2, "S$", "SG"},
	{"SHP", 2, "£", "SH"},
	{"SLE", 2, "Le", "SL"},
	{"SLL", 2, "Le", "SL"},
	{"SOS", 2, "Sh", "SO"},
	{"SPL", 2, "SPL", "SP"},
	{"SRD", 2, "SR$", "SR"},
	{"SSP", 2, "£", "SS"},
	{"STN", 2, "Db", "ST"},
	{"SVC", 2, "₡", "SV"},
	{"SYP", 2, "£", "SY"},
	{"SZL", 2, "L", "SZ"},

	// T
	{"THB", 2, "฿", "TH"},
	{"TJS", 2, "ЅМ", "TJ"},
	{"TMT", 2, "m", "TM"},
	{"TND", 3, "د.ت", "TN"},
	{"TOP", 2, "T$", "TO"},
	{"TRY", 2, "₺", "TR"},
	{"TTD", 2, "TT$", "TT"},
	{"TVD", 2, "$", "TV"},
	{"TWD", 2, "NT$", "TW"},
	{"TZS", 2, "Sh", "TZ"},

	// U
	{"UAH", 2, "₴", "UA"},
	{"UGX", 0, "Sh", "UG"},
	{"USD", 2, "$", "US"},
	{"USN", 2, "$", "US"},
	{"UYI", 0, "UYI", "UY"},
	{"UYU", 2, "$U", "UY"},
	{"UYW", 4, "UYW", "UY"},
	{"UZS", 2, "сўм", "UZ"},

	// V
	{"VED", 2, "Bs.D", "VE"},
	{"VES", 2, "Bs.S", "VE"},
	{"VND", 0, "₫", "VN"},
	{"VUV", 0, "Vt", "VU"},

	// W
	{"WST", 2, "T", "WS"},

	// X
	{"XAF", 0, "Fr", "CM"},
	{"XAG", 0, "oz t", "XX"},
	{"XAU", 0, "oz t", "XX"},
	{"XBA", 0, "XBA", "XX"},
	{"XBB", 0, "XBB", "XX"},
	{"XBC", 0, "XBC", "XX"},
	{"XBD", 0, "XBD", "XX"},
	{"XCD", 2, "EC$", "AG"},
	{"XDR", 0, "SDR", "XX"},
	{"XOF", 0, "Fr", "BJ"},
	{"XPD", 0, "oz t", "XX"},
	{"XPF", 0, "Fr", "PF"},
	{"XPT", 0, "oz t", "XX"},
	{"XSU", 0, "XSU", "XX"},
	{"XTS", 0, "XTS", "XX"},
	{"XUA", 0, "XUA", "XX"},
	{"XXX", 0, "XXX", "XX"},

	// Y
	{"YER", 2, "﷼", "YE"},

	// Z
	{"ZAR", 2, "R", "ZA"},
	{"ZMW", 2, "ZK", "ZM"},
	{"ZWL", 2, "Z$", "ZW"},

	// Cryptocurrencies
	{"BTC", 8, "₿", "XX"},
	{"ETH", 18, "Ξ", "XX"},
}
