//go:build ignore

package main

import (
	"fmt"

	"github.com/oarkflow/money"
)

func main() {
	// Create various currency amounts
	usd := money.MustCurrency("USD")
	inr := money.RegisterCurrencyFull("INR", "₹", "Indian Rupee", 2)
	eur := money.MustCurrency("EUR")

	amount1 := money.NewFromMinor(1234567, usd) // $12,345.67
	amount2 := money.NewFromMinor(9876543, inr) // ₹98,765.43
	amount3 := money.NewFromMinor(5555555, eur) // €55,555.55

	fmt.Println("=== Functional Options Pattern for Money Formatting ===\n")

	// Default formatting (auto-detects locale based on currency)
	fmt.Println("1. Default Formatting (auto locale):")
	fmt.Printf("   USD: %s\n", amount1.Format())
	fmt.Printf("   INR: %s\n", amount2.Format())
	fmt.Printf("   EUR: %s\n", amount3.Format())

	// Specify locale with WithLocale
	fmt.Println("\n2. With Explicit Locale:")
	fmt.Printf("   USD in en_US: %s\n", amount1.Format(money.WithLocale(money.LocaleEnUS)))
	fmt.Printf("   USD in de_DE: %s\n", amount1.Format(money.WithLocale(money.LocaleDeDE)))
	fmt.Printf("   INR in hi_IN: %s\n", amount2.Format(money.WithLocale(money.LocaleHiIN)))

	// Remove symbol with WithoutSymbol
	fmt.Println("\n3. Without Symbol:")
	fmt.Printf("   USD: %s\n", amount1.Format(money.WithoutSymbol()))
	fmt.Printf("   INR: %s\n", amount2.Format(money.WithoutSymbol()))
	fmt.Printf("   EUR: %s\n", amount3.Format(money.WithoutSymbol()))

	// Remove grouping with WithoutComma
	fmt.Println("\n4. Without Grouping (commas):")
	fmt.Printf("   USD: %s\n", amount1.Format(money.WithoutComma()))
	fmt.Printf("   INR: %s\n", amount2.Format(money.WithoutComma()))
	fmt.Printf("   EUR: %s\n", amount3.Format(money.WithoutComma()))

	// Combine multiple options
	fmt.Println("\n5. Combining Options:")
	fmt.Printf("   USD (en_US, no symbol):        %s\n",
		amount1.Format(money.WithLocale(money.LocaleEnUS), money.WithoutSymbol()))
	fmt.Printf("   USD (de_DE, no comma):         %s\n",
		amount1.Format(money.WithLocale(money.LocaleDeDE), money.WithoutComma()))
	fmt.Printf("   INR (no symbol, no comma):     %s\n",
		amount2.Format(money.WithoutSymbol(), money.WithoutComma()))
	fmt.Printf("   EUR (fr_FR, no symbol, comma): %s\n",
		amount3.Format(money.WithLocale(money.LocaleFrFR), money.WithoutSymbol(), money.WithoutComma()))

	// Cross-locale formatting
	fmt.Println("\n6. Cross-Locale Formatting:")
	fmt.Printf("   USD in Indian locale:    %s\n", amount1.Format(money.WithLocale(money.LocaleHiIN)))
	fmt.Printf("   INR in US locale:        %s\n", amount2.Format(money.WithLocale(money.LocaleEnUS)))
	fmt.Printf("   EUR in Japanese locale:  %s\n", amount3.Format(money.WithLocale(money.LocaleJaJP)))

	// Order doesn't matter for functional options
	fmt.Println("\n7. Order Independence:")
	fmt.Printf("   Options: WithLocale, WithoutSymbol, WithoutComma\n")
	fmt.Printf("   Result: %s\n", amount1.Format(
		money.WithLocale(money.LocaleEnUS),
		money.WithoutSymbol(),
		money.WithoutComma()))
	fmt.Printf("   Options: WithoutComma, WithoutSymbol, WithLocale\n")
	fmt.Printf("   Result: %s\n", amount1.Format(
		money.WithoutComma(),
		money.WithoutSymbol(),
		money.WithLocale(money.LocaleEnUS)))

	fmt.Println("\n=== Benefits of Functional Options ===")
	fmt.Println("✓ Type-safe - compiler catches errors")
	fmt.Println("✓ Self-documenting - clear what each option does")
	fmt.Println("✓ Composable - combine options as needed")
	fmt.Println("✓ Order-independent - options can be in any order")
	fmt.Println("✓ Extensible - easy to add new options later")
}
