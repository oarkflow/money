//go:build ignore

package main

import (
	"fmt"

	"github.com/oarkflow/money"
)

func main() {
	// Register currencies
	usd := money.RegisterCurrency("USD", 2)
	eur := money.RegisterCurrency("EUR", 2)
	jpy := money.RegisterCurrency("JPY", 0) // Japanese Yen has no decimals

	fmt.Println("=== ParseAny: Handle Multiple Types ===\n")

	// Parse string with currency
	m1, _ := money.ParseAny("100.50", usd)
	fmt.Printf("ParseAny(\"100.50\", USD): %s\n", m1)

	// Parse float64
	m2, _ := money.ParseAny(100.50, usd)
	fmt.Printf("ParseAny(100.50, USD):   %s\n", m2)

	// Parse int64 (treated as minor units - cents)
	m3, _ := money.ParseAny(int64(10050), usd)
	fmt.Printf("ParseAny(10050, USD):    %s (10050 cents)\n", m3)

	// Parse int
	m4, _ := money.ParseAny(100, usd)
	fmt.Printf("ParseAny(100, USD):      %s (100 cents = $1.00)\n", m4)

	// Parse string with currency code included
	m5, _ := money.ParseAny("USD 250.75")
	fmt.Printf("ParseAny(\"USD 250.75\"):  %s (currency from string)\n", m5)

	fmt.Println("\n=== WithCurrency: Change Currency ===\n")

	// Create money in USD
	original := money.NewFromFloat(100.50, usd)
	fmt.Printf("Original: %s (%.2f)\n", original, original.Float64())

	// Change to EUR (keeps same numeric value)
	asEuro := original.WithCurrency(eur)
	fmt.Printf("As EUR:   %s (%.2f)\n", asEuro, asEuro.Float64())

	// Change to JPY (no decimals)
	asYen := original.WithCurrency(jpy)
	fmt.Printf("As JPY:   %s (%.0f) - note: JPY has no decimals\n", asYen, asYen.Float64())

	fmt.Println("\n=== Real-World Example ===\n")

	// User input could be any type
	processPayment := func(amount any, curr money.Currency) {
		m, err := money.ParseAny(amount, curr)
		if err != nil {
			fmt.Printf("Error parsing %v: %v\n", amount, err)
			return
		}
		fmt.Printf("Processing payment: %s (Minor units: %d)\n", m, m.Minor())
	}

	processPayment("125.50", usd)
	processPayment(125.50, usd)
	processPayment(12550, usd) // cents

	// Special case: string with currency included
	m, err := money.ParseAny("EUR 99.99")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Processing payment: %s (Minor units: %d)\n", m, m.Minor())
	}

	fmt.Println("\n=== Currency Conversion Scenario ===\n")

	// Scenario: You have an amount but don't know currency upfront
	amount, _ := money.ParseAny(50000, usd) // 50000 cents
	fmt.Printf("Original amount: %s\n", amount)

	// Later you find out it should be EUR
	corrected := amount.WithCurrency(eur)
	fmt.Printf("Corrected currency: %s\n", corrected)

	// Or handle API response that doesn't include currency
	apiAmount := 15750 // cents from API
	apiMoney, _ := money.ParseAny(apiAmount, usd)
	fmt.Printf("\nAPI amount as USD: %s\n", apiMoney)

	// User selects different currency
	apiMoney = apiMoney.WithCurrency(eur)
	fmt.Printf("User selected EUR: %s\n", apiMoney)
}
