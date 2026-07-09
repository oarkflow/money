//go:build ignore

package main

import (
	"fmt"

	"github.com/oarkflow/money"
)

func main() {
	// Test Parse with variadic currency parameter
	fmt.Println("Testing Parse with variadic currency:")

	// Parse with currency specified
	m1, err := money.Parse("100.50", money.USD)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Parse('100.50', 'USD'): %v\n", m1)
	}

	// Parse without currency (original behavior)
	m2, err := money.Parse("USD 100.50")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("Parse('USD 100.50'): %s\n", m2)
	}

	// Test Zero function
	fmt.Println("\nTesting Zero function:")
	zero1 := money.Zero(money.USD)
	fmt.Printf("Zero(USD): %s, IsZero: %v\n", zero1, zero1.IsZero())

	zero2 := money.Zero(money.EUR)
	fmt.Printf("Zero(EUR): %s, IsZero: %v\n", zero2, zero2.IsZero())

	// Verify they're different currencies
	fmt.Printf("USD Zero equals EUR Zero: %v\n", zero1.Equals(zero2))
}
