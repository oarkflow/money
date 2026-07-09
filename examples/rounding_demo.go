//go:build ignore

package main

import (
	"fmt"

	"github.com/oarkflow/money"
)

func main() {
	fmt.Println("=== NewFromFloat with Optional Rounding Demo ===\n")

	// Test value that shows rounding differences
	value := 1234.565

	fmt.Printf("Converting %.3f to different currencies with various rounding modes:\n\n", value)

	// 1. Default rounding (HALF_UP)
	fmt.Println("1. Default Rounding (HALF_UP - not specified):")
	usd1 := money.USD.NewFromFloat(value)
	eur1 := money.EUR.NewFromFloat(value)
	inr1 := money.INR.NewFromFloat(value)
	fmt.Printf("   USD: %s (%.2f minor units)\n", usd1.Format(), float64(usd1.Minor())/100)
	fmt.Printf("   EUR: %s (%.2f minor units)\n", eur1.Format(), float64(eur1.Minor())/100)
	fmt.Printf("   INR: %s (%.2f minor units)\n", inr1.Format(), float64(inr1.Minor())/100)

	// 2. Explicit HALF_UP
	fmt.Println("\n2. Explicit HALF_UP:")
	usd2 := money.USD.NewFromFloat(value, money.HALF_UP)
	fmt.Printf("   USD: %s (%.2f minor units)\n", usd2.Format(), float64(usd2.Minor())/100)

	// 3. HALF_DOWN
	fmt.Println("\n3. HALF_DOWN:")
	usd3 := money.USD.NewFromFloat(value, money.HALF_DOWN)
	fmt.Printf("   USD: %s (%.2f minor units)\n", usd3.Format(), float64(usd3.Minor())/100)

	// 4. HALF_EVEN (Banker's rounding)
	fmt.Println("\n4. HALF_EVEN (Banker's rounding):")
	usd4 := money.USD.NewFromFloat(value, money.HALF_EVEN)
	fmt.Printf("   USD: %s (%.2f minor units)\n", usd4.Format(), float64(usd4.Minor())/100)

	// 5. UP (towards positive infinity)
	fmt.Println("\n5. UP:")
	usd5 := money.USD.NewFromFloat(value, money.UP)
	fmt.Printf("   USD: %s (%.2f minor units)\n", usd5.Format(), float64(usd5.Minor())/100)

	// 6. DOWN (towards zero / truncate)
	fmt.Println("\n6. DOWN (truncate):")
	usd6 := money.USD.NewFromFloat(value, money.DOWN)
	fmt.Printf("   USD: %s (%.2f minor units)\n", usd6.Format(), float64(usd6.Minor())/100)

	// Demonstrate with different values
	fmt.Println("\n=== Rounding Different Values ===\n")

	testValues := []float64{1.125, 1.135, 1.145, 1.155, 1.165}

	for _, val := range testValues {
		halfUp := money.USD.NewFromFloat(val, money.HALF_UP)
		halfDown := money.USD.NewFromFloat(val, money.HALF_DOWN)
		halfEven := money.USD.NewFromFloat(val, money.HALF_EVEN)

		fmt.Printf("%.3f -> HALF_UP: %s | HALF_DOWN: %s | HALF_EVEN: %s\n",
			val,
			halfUp.Format(),
			halfDown.Format(),
			halfEven.Format())
	}

	// Demonstrate with cryptocurrencies (high precision)
	fmt.Println("\n=== High Precision (Cryptocurrencies) ===\n")

	btcValue := 0.123456789
	fmt.Printf("BTC value: %.9f\n", btcValue)
	fmt.Printf("   Default:   %s\n", money.BTC.NewFromFloat(btcValue).Format())
	fmt.Printf("   HALF_UP:   %s\n", money.BTC.NewFromFloat(btcValue, money.HALF_UP).Format())
	fmt.Printf("   HALF_DOWN: %s\n", money.BTC.NewFromFloat(btcValue, money.HALF_DOWN).Format())
	fmt.Printf("   DOWN:      %s\n", money.BTC.NewFromFloat(btcValue, money.DOWN).Format())

	// Using global NewFromFloat function
	fmt.Println("\n=== Using Global Function ===\n")

	// Default rounding
	m1 := money.NewFromFloat(99.995, money.USD)
	fmt.Printf("NewFromFloat(99.995, USD): %s (default HALF_UP)\n", m1.Format())

	// With explicit rounding
	m2 := money.NewFromFloat(99.995, money.USD, money.HALF_DOWN)
	fmt.Printf("NewFromFloat(99.995, USD, HALF_DOWN): %s\n", m2.Format())

	m3 := money.NewFromFloat(99.995, money.USD, money.HALF_EVEN)
	fmt.Printf("NewFromFloat(99.995, USD, HALF_EVEN): %s\n", m3.Format())

	fmt.Println("\n=== Summary ===")
	fmt.Println("✓ Rounding parameter is optional - defaults to HALF_UP")
	fmt.Println("✓ Works with both Currency methods and global functions")
	fmt.Println("✓ Supports all rounding modes: HALF_UP, HALF_DOWN, HALF_EVEN, UP, DOWN")
	fmt.Println("✓ Especially important for high-precision values and edge cases")
}
