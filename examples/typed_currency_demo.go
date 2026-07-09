//go:build ignore

package main

import (
	"fmt"

	"github.com/oarkflow/money"
)

func main() {
	fmt.Println("=== Type-Safe Currency Examples ===\n")

	// 1. Using pre-defined typed currency constants
	fmt.Println("1. Using Typed Currency Constants:")
	amount1 := money.NewFromMinor(123456, money.USD)
	amount2 := money.NewFromMinor(987654, money.EUR)
	amount3 := money.NewFromMinor(555555, money.INR)

	fmt.Printf("   USD: %s (Code: %s, Symbol: %s, Decimals: %d)\n",
		amount1.Format(), money.USD.Code, money.USD.Symbol, money.USD.Decimals)
	fmt.Printf("   EUR: %s (Code: %s, Symbol: %s, Decimals: %d)\n",
		amount2.Format(), money.EUR.Code, money.EUR.Symbol, money.EUR.Decimals)
	fmt.Printf("   INR: %s (Code: %s, Symbol: %s, Decimals: %d)\n",
		amount3.Format(), money.INR.Code, money.INR.Symbol, money.INR.Decimals)

	// 2. Using Currency methods to create Money
	fmt.Println("\n2. Using Currency Methods:")
	usdAmount := money.USD.New(1000)                                // $1000.00
	eurAmount := money.EUR.NewFromMinor(250000)                     // €2500.00
	inrAmount := money.INR.NewFromFloat(1234.56)                    // Default rounding (HALF_UP)
	inrAmount2 := money.INR.NewFromFloat(1234.565, money.HALF_EVEN) // Explicit rounding

	fmt.Printf("   USD.New(1000): %s\n", usdAmount.Format())
	fmt.Printf("   EUR.NewFromMinor(250000): %s\n", eurAmount.Format())
	fmt.Printf("   INR.NewFromFloat(1234.56): %s\n", inrAmount.Format())
	fmt.Printf("   INR.NewFromFloat(1234.565, HALF_EVEN): %s\n", inrAmount2.Format())

	// 3. Zero values
	fmt.Println("\n3. Zero Values:")
	fmt.Printf("   USD.Zero(): %s\n", money.USD.Zero().Format())
	fmt.Printf("   EUR.Zero(): %s\n", money.EUR.Zero().Format())
	fmt.Printf("   JPY.Zero(): %s\n", money.JPY.Zero().Format())

	// 4. Currency equality and validation
	fmt.Println("\n4. Currency Comparison:")
	fmt.Printf("   USD == USD: %v\n", money.USD.Equals(money.USD))
	fmt.Printf("   USD == EUR: %v\n", money.USD.Equals(money.EUR))
	fmt.Printf("   USD.IsValid(): %v\n", money.USD.IsValid())

	// 5. Using different currency types
	fmt.Println("\n5. Various Currency Types:")

	// Americas
	fmt.Println("   Americas:")
	fmt.Printf("      USD: %s\n", money.USD.New(100).Format())
	fmt.Printf("      CAD: %s\n", money.CAD.New(100).Format())
	fmt.Printf("      MXN: %s\n", money.MXN.New(100).Format())
	fmt.Printf("      BRL: %s\n", money.BRL.New(100).Format())

	// Asia Pacific
	fmt.Println("   Asia Pacific:")
	fmt.Printf("      JPY: %s\n", money.JPY.New(10000).Format())
	fmt.Printf("      CNY: %s\n", money.CNY.New(100).Format())
	fmt.Printf("      KRW: %s\n", money.KRW.New(100000).Format())
	fmt.Printf("      SGD: %s\n", money.SGD.New(100).Format())
	fmt.Printf("      HKD: %s\n", money.HKD.New(100).Format())
	fmt.Printf("      THB: %s\n", money.THB.New(100).Format())
	fmt.Printf("      MYR: %s\n", money.MYR.New(100).Format())
	fmt.Printf("      NPR: %s\n", money.NPR.New(100).Format())

	// Middle East
	fmt.Println("   Middle East:")
	fmt.Printf("      SAR: %s\n", money.SAR.New(100).Format())
	fmt.Printf("      AED: %s\n", money.AED.New(100).Format())
	fmt.Printf("      ILS: %s\n", money.ILS.New(100).Format())

	// Africa
	fmt.Println("   Africa:")
	fmt.Printf("      ZAR: %s\n", money.ZAR.New(100).Format())
	fmt.Printf("      NGN: %s\n", money.NGN.New(100).Format())
	fmt.Printf("      KES: %s\n", money.KES.New(100).Format())

	// Cryptocurrencies
	fmt.Println("   Cryptocurrencies:")
	fmt.Printf("      BTC: %s\n", money.BTC.NewFromFloat(0.00123456).Format())
	fmt.Printf("      ETH: %s\n", money.ETH.NewFromFloat(1.23456789).Format())

	// 6. Arithmetic with typed currencies
	// 6. Arithmetic with typed currencies
	fmt.Println("\n6. Arithmetic Operations:")
	a := money.USD.New(100)
	b := money.USD.New(50)

	sum, _ := a.Add(b)
	diff, _ := a.Sub(b)
	product, _ := a.Mul(2)
	quotient, _ := a.Div(4)

	fmt.Printf("   %s + %s = %s\n", a.Format(), b.Format(), sum.Format())
	fmt.Printf("   %s - %s = %s\n", a.Format(), b.Format(), diff.Format())
	fmt.Printf("   %s * 2 = %s\n", a.Format(), product.Format())
	fmt.Printf("   %s / 4 = %s\n", a.Format(), quotient.Format())

	// 7. Cross-locale formatting with typed currencies
	fmt.Println("\n7. Cross-Locale Formatting:")
	amount := money.USD.New(12345)
	fmt.Printf("   USD in en_US: %s\n", amount.Format(money.WithLocale(money.LocaleEnUS)))
	fmt.Printf("   USD in de_DE: %s\n", amount.Format(money.WithLocale(money.LocaleDeDE)))
	fmt.Printf("   USD in fr_FR: %s\n", amount.Format(money.WithLocale(money.LocaleFrFR)))
	fmt.Printf("   USD in ja_JP: %s\n", amount.Format(money.WithLocale(money.LocaleJaJP)))

	// 8. Type safety demonstration
	fmt.Println("\n8. Type Safety:")
	fmt.Println("   ✓ Typed currencies prevent typos at compile time")
	fmt.Println("   ✓ IDE autocomplete works with currency constants")
	fmt.Println("   ✓ No need to remember 3-letter codes")
	fmt.Println("   ✓ Refactoring tools can find all usages")

	// 9. Comparing with string-based approach
	fmt.Println("\n9. Comparison:")
	fmt.Println("   Old way: money.MustCurrency(\"USD\") // runtime string lookup")
	fmt.Println("   New way: money.USD                  // compile-time constant")
	fmt.Println()
	fmt.Println("   Old way: money.NewFromMinor(100, money.MustCurrency(\"USD\"))")
	fmt.Println("   New way: money.USD.NewFromMinor(100)")
}
