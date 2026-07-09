//go:build ignore

package main

import (
	"fmt"

	"github.com/oarkflow/money"
)

func main() {
	// Create money amounts with different typed currencies
	amount1 := money.USD.NewFromMinor(1234567) // $12,345.67
	amount2 := money.INR.NewFromMinor(9876543) // ₹98,765.43
	amount3 := money.MYR.NewFromMinor(5555555) // RM55,555.55
	amount4 := money.NPR.NewFromMinor(7777777) // रु77,777.77

	fmt.Println("=== Formatting Options Demonstration ===\n")

	// USD Examples
	fmt.Println("USD Amount: $12,345.67")
	fmt.Printf("  Default:                   %s\n", amount1.Format())
	fmt.Printf("  en_US (with symbol):       %s\n", amount1.Format(money.WithLocale(money.LocaleEnUS)))
	fmt.Printf("  en_US (no symbol):         %s\n", amount1.Format(money.WithLocale(money.LocaleEnUS), money.WithoutSymbol()))
	fmt.Printf("  en_US (no grouping):       %s\n", amount1.Format(money.WithLocale(money.LocaleEnUS), money.WithoutComma()))
	fmt.Printf("  en_US (no symbol/group):   %s\n", amount1.Format(money.WithLocale(money.LocaleEnUS), money.WithoutSymbol(), money.WithoutComma()))
	fmt.Printf("  de_DE (German):            %s\n", amount1.Format(money.WithLocale(money.LocaleDeDE)))
	fmt.Printf("  de_DE (no grouping):       %s\n", amount1.Format(money.WithLocale(money.LocaleDeDE), money.WithoutComma()))

	// INR Examples
	fmt.Println("\nINR Amount: ₹98,765.43")
	fmt.Printf("  Default (hi_IN):           %s\n", amount2.Format())
	fmt.Printf("  hi_IN (with symbol):       %s\n", amount2.Format(money.WithLocale(money.LocaleHiIN)))
	fmt.Printf("  hi_IN (no symbol):         %s\n", amount2.Format(money.WithLocale(money.LocaleHiIN), money.WithoutSymbol()))
	fmt.Printf("  hi_IN (no grouping):       %s\n", amount2.Format(money.WithLocale(money.LocaleHiIN), money.WithoutComma()))
	fmt.Printf("  hi_IN (no symbol/group):   %s\n", amount2.Format(money.WithLocale(money.LocaleHiIN), money.WithoutSymbol(), money.WithoutComma()))

	// MYR Examples
	fmt.Println("\nMYR Amount: RM55,555.55")
	fmt.Printf("  Default (ms_MY):           %s\n", amount3.Format())
	fmt.Printf("  ms_MY (with symbol):       %s\n", amount3.Format(money.WithLocale(money.LocaleMsMY)))
	fmt.Printf("  ms_MY (no symbol):         %s\n", amount3.Format(money.WithLocale(money.LocaleMsMY), money.WithoutSymbol()))
	fmt.Printf("  ms_MY (no grouping):       %s\n", amount3.Format(money.WithLocale(money.LocaleMsMY), money.WithoutComma()))
	fmt.Printf("  ms_MY (no symbol/group):   %s\n", amount3.Format(money.WithLocale(money.LocaleMsMY), money.WithoutSymbol(), money.WithoutComma()))

	// NPR Examples
	fmt.Println("\nNPR Amount: Rs77,777.77")
	fmt.Printf("  Default (ne_NP):           %s\n", amount4.Format())
	fmt.Printf("  ne_NP (with symbol):       %s\n", amount4.Format(money.WithLocale(money.LocaleNeNP)))
	fmt.Printf("  ne_NP (no symbol):         %s\n", amount4.Format(money.WithLocale(money.LocaleNeNP), money.WithoutSymbol()))
	fmt.Printf("  ne_NP (no grouping):       %s\n", amount4.Format(money.WithLocale(money.LocaleNeNP), money.WithoutComma()))
	fmt.Printf("  ne_NP (no symbol/group):   %s\n", amount4.Format(money.WithLocale(money.LocaleNeNP), money.WithoutSymbol(), money.WithoutComma()))

	// Cross-locale formatting
	fmt.Println("\n=== Cross-Locale Formatting ===")
	fmt.Printf("USD in German format:      %s\n", amount1.Format(money.WithLocale(money.LocaleDeDE)))
	fmt.Printf("USD in French format:      %s\n", amount1.Format(money.WithLocale(money.LocaleFrFR)))
	fmt.Printf("INR in US format:          %s\n", amount2.Format(money.WithLocale(money.LocaleEnUS)))
	fmt.Printf("INR in Japanese format:    %s\n", amount2.Format(money.WithLocale(money.LocaleJaJP)))
}
