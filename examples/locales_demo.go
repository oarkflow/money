//go:build ignore

package main

import (
	"fmt"

	"github.com/oarkflow/money"
)

func main() {
	// Demonstrate all available locales using typed currency
	amount := money.USD.NewFromMinor(123456) // $1,234.56

	fmt.Println("=== Money Formatting Across Different Locales ===")
	fmt.Printf("Amount (default): %s\n", amount.Format())
	fmt.Printf("Amount (no symbol): %s\n\n", amount.Format(money.WithLocale(money.LocaleEnUS), money.WithoutSymbol()))

	// Americas
	fmt.Println("Americas:")
	fmt.Printf("  US (en_US):      %s\n", amount.Format(money.WithLocale(money.LocaleEnUS)))
	fmt.Printf("  Canada EN:       %s\n", amount.Format(money.WithLocale(money.LocaleEnCA)))
	fmt.Printf("  Canada FR:       %s\n", amount.Format(money.WithLocale(money.LocaleFrCA)))
	fmt.Printf("  Mexico:          %s\n", amount.Format(money.WithLocale(money.LocaleEsMX)))
	fmt.Printf("  Brazil:          %s\n", amount.Format(money.WithLocale(money.LocalePtBR)))
	fmt.Printf("  Argentina:       %s\n", amount.Format(money.WithLocale(money.LocaleEsAR)))

	// Europe
	fmt.Println("\nEurope:")
	fmt.Printf("  UK:              %s\n", amount.Format(money.WithLocale(money.LocaleEnGB)))
	fmt.Printf("  Germany:         %s\n", amount.Format(money.WithLocale(money.LocaleDeDE)))
	fmt.Printf("  France:          %s\n", amount.Format(money.WithLocale(money.LocaleFrFR)))
	fmt.Printf("  Spain:           %s\n", amount.Format(money.WithLocale(money.LocaleEsES)))
	fmt.Printf("  Italy:           %s\n", amount.Format(money.WithLocale(money.LocaleItIT)))
	fmt.Printf("  Netherlands:     %s\n", amount.Format(money.WithLocale(money.LocaleNlNL)))
	fmt.Printf("  Sweden:          %s\n", amount.Format(money.WithLocale(money.LocaleSvSE)))
	fmt.Printf("  Switzerland DE:  %s\n", amount.Format(money.WithLocale(money.LocaleDeCH)))
	fmt.Printf("  Poland:          %s\n", amount.Format(money.WithLocale(money.LocalePlPL)))
	fmt.Printf("  Russia:          %s\n", amount.Format(money.WithLocale(money.LocaleRuRU)))
	fmt.Printf("  Turkey:          %s\n", amount.Format(money.WithLocale(money.LocaleTrTR)))

	// Asia Pacific
	fmt.Println("\nAsia Pacific:")
	fmt.Printf("  Japan:           %s\n", amount.Format(money.WithLocale(money.LocaleJaJP)))
	fmt.Printf("  China:           %s\n", amount.Format(money.WithLocale(money.LocaleZhCN)))
	fmt.Printf("  Hong Kong:       %s\n", amount.Format(money.WithLocale(money.LocaleZhHK)))
	fmt.Printf("  Korea:           %s\n", amount.Format(money.WithLocale(money.LocaleKoKR)))
	fmt.Printf("  India:           %s\n", amount.Format(money.WithLocale(money.LocaleHiIN)))
	fmt.Printf("  Malaysia:        %s\n", amount.Format(money.WithLocale(money.LocaleMsMY)))
	fmt.Printf("  Nepal:           %s\n", amount.Format(money.WithLocale(money.LocaleNeNP)))
	fmt.Printf("  Thailand:        %s\n", amount.Format(money.WithLocale(money.LocaleThTH)))
	fmt.Printf("  Indonesia:       %s\n", amount.Format(money.WithLocale(money.LocaleIdID)))
	fmt.Printf("  Vietnam:         %s\n", amount.Format(money.WithLocale(money.LocaleViVN)))
	fmt.Printf("  Philippines:     %s\n", amount.Format(money.WithLocale(money.LocaleFilPH)))
	fmt.Printf("  Singapore:       %s\n", amount.Format(money.WithLocale(money.LocaleEnSG)))
	fmt.Printf("  Australia:       %s\n", amount.Format(money.WithLocale(money.LocaleEnAU)))

	// Middle East & Africa
	fmt.Println("\nMiddle East & Africa:")
	fmt.Printf("  Saudi Arabia:    %s\n", amount.Format(money.WithLocale(money.LocaleArSA)))
	fmt.Printf("  UAE:             %s\n", amount.Format(money.WithLocale(money.LocaleArAE)))
	fmt.Printf("  Israel:          %s\n", amount.Format(money.WithLocale(money.LocaleHeIL)))
	fmt.Printf("  South Africa:    %s\n", amount.Format(money.WithLocale(money.LocaleEnZA)))

	// Demonstrate Format() method with different options
	fmt.Println("\n=== Format() Method Variations ===")
	fmt.Printf("amount.Format() = %s (default locale based on currency)\n", amount.Format())
	fmt.Printf("amount.Format(WithLocale(LocaleEnUS)) = %s\n", amount.Format(money.WithLocale(money.LocaleEnUS)))
	fmt.Printf("amount.Format(WithLocale(LocaleEnUS), WithoutSymbol()) = %s (no symbol)\n", amount.Format(money.WithLocale(money.LocaleEnUS), money.WithoutSymbol()))
	fmt.Printf("amount.Format(WithLocale(LocaleEnUS), WithoutComma()) = %s (no grouping)\n", amount.Format(money.WithLocale(money.LocaleEnUS), money.WithoutComma()))
	fmt.Printf("amount.Format(WithLocale(LocaleEnUS), WithoutSymbol(), WithoutComma()) = %s (no symbol, no grouping)\n", amount.Format(money.WithLocale(money.LocaleEnUS), money.WithoutSymbol(), money.WithoutComma()))
	fmt.Printf("amount.Format(WithLocale(LocaleDeDE)) = %s\n", amount.Format(money.WithLocale(money.LocaleDeDE)))
	fmt.Printf("amount.Format(WithLocale(LocaleDeDE), WithoutSymbol()) = %s (no symbol)\n", amount.Format(money.WithLocale(money.LocaleDeDE), money.WithoutSymbol()))
	fmt.Printf("amount.Format(WithLocale(LocaleDeDE), WithoutComma()) = %s (no grouping)\n", amount.Format(money.WithLocale(money.LocaleDeDE), money.WithoutComma()))
}
