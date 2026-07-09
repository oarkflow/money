//go:build ignore

package main

import (
	"fmt"

	"github.com/oarkflow/money"
)

func main() {
	// Register currencies
	inr := money.RegisterCurrencyFull("INR", "₹", "Indian Rupee", 2)
	myr := money.RegisterCurrencyFull("MYR", "RM", "Malaysian Ringgit", 2)
	npr := money.RegisterCurrencyFull("NPR", "रू", "Nepali Rupee", 2)
	jpy := money.RegisterCurrencyFull("JPY", "¥", "Japanese Yen", 0)
	eur := money.MustCurrency("EUR")

	fmt.Println("=== Currency-Specific Locale Defaults ===\n")

	// Indian Rupee
	inrAmount := money.NewFromMinor(123456, inr)
	fmt.Println("Indian Rupee (INR):")
	fmt.Printf("  Default (auto locale): %s\n", inrAmount.Format())
	fmt.Printf("  With symbol:           %s\n", inrAmount.Format(money.WithLocale(money.LocaleHiIN)))
	fmt.Printf("  Without symbol:        %s\n", inrAmount.Format(money.WithLocale(money.LocaleHiIN), money.WithoutSymbol()))

	// Malaysian Ringgit
	fmt.Println("\nMalaysian Ringgit (MYR):")
	myrAmount := money.NewFromMinor(567890, myr)
	fmt.Printf("  Default (auto locale): %s\n", myrAmount.Format())
	fmt.Printf("  With symbol:           %s\n", myrAmount.Format(money.WithLocale(money.LocaleMsMY)))
	fmt.Printf("  Without symbol:        %s\n", myrAmount.Format(money.WithLocale(money.LocaleMsMY), money.WithoutSymbol()))

	// Nepali Rupee
	fmt.Println("\nNepali Rupee (NPR):")
	nprAmount := money.NewFromMinor(987654, npr)
	fmt.Printf("  Default (auto locale): %s\n", nprAmount.Format())
	fmt.Printf("  With symbol:           %s\n", nprAmount.Format(money.WithLocale(money.LocaleNeNP)))
	fmt.Printf("  Without symbol:        %s\n", nprAmount.Format(money.WithLocale(money.LocaleNeNP), money.WithoutSymbol()))

	// Japanese Yen (0 decimal places)
	fmt.Println("\nJapanese Yen (JPY) - no decimals:")
	jpyAmount := money.NewFromMinor(12345, jpy)
	fmt.Printf("  Default (auto locale): %s\n", jpyAmount.Format())
	fmt.Printf("  With symbol:           %s\n", jpyAmount.Format(money.WithLocale(money.LocaleJaJP)))
	fmt.Printf("  Without symbol:        %s\n", jpyAmount.Format(money.WithLocale(money.LocaleJaJP), money.WithoutSymbol()))

	// Euro
	fmt.Println("\nEuro (EUR):")
	eurAmount := money.NewFromMinor(234567, eur)
	fmt.Printf("  Default (auto locale): %s\n", eurAmount.Format())
	fmt.Printf("  German locale:         %s\n", eurAmount.Format(money.WithLocale(money.LocaleDeDE)))
	fmt.Printf("  French locale:         %s\n", eurAmount.Format(money.WithLocale(money.LocaleFrFR)))
	fmt.Printf("  Spanish locale:        %s\n", eurAmount.Format(money.WithLocale(money.LocaleEsES)))
	fmt.Printf("  No symbol:             %s\n", eurAmount.Format(money.WithLocale(money.LocaleDeDE), money.WithoutSymbol()))

	fmt.Println("\n=== Cross-Locale Formatting ===")
	fmt.Println("Same amount in different locales:")
	amount := money.NewFromMinor(999999, inr)
	fmt.Printf("  en_US: %s\n", amount.Format(money.WithLocale(money.LocaleEnUS)))
	fmt.Printf("  de_DE: %s\n", amount.Format(money.WithLocale(money.LocaleDeDE)))
	fmt.Printf("  fr_FR: %s\n", amount.Format(money.WithLocale(money.LocaleFrFR)))
	fmt.Printf("  hi_IN: %s\n", amount.Format(money.WithLocale(money.LocaleHiIN)))
	fmt.Printf("  ja_JP: %s\n", amount.Format(money.WithLocale(money.LocaleJaJP)))
}
