//go:build ignore

package main

import (
	"fmt"
	"strings"

	"github.com/oarkflow/money"
)

func main() {
	// Register USD with 2 decimal places
	usd := money.RegisterCurrency("USD", 2)

	// Example 1: $100.50
	m1 := money.NewFromFloat(100.50, usd)
	fmt.Println("Example 1: $100.50")
	fmt.Printf("  Minor():  %d (cents/smallest unit)\n", m1.Minor())
	fmt.Printf("  Amount(): %d (dollars/major unit - INTEGER ONLY)\n", m1.Amount())
	fmt.Printf("  String(): %s (formatted display)\n\n", m1)

	// Example 2: $100.00
	m2 := money.New(100, usd)
	fmt.Println("Example 2: $100.00")
	fmt.Printf("  Minor():  %d (cents)\n", m2.Minor())
	fmt.Printf("  Amount(): %d (dollars)\n", m2.Amount())
	fmt.Printf("  String(): %s\n\n", m2)

	// Example 3: Created from 10050 cents
	m3 := money.NewFromMinor(10050, usd)
	fmt.Println("Example 3: Created from 10050 cents")
	fmt.Printf("  Minor():  %d (cents)\n", m3.Minor())
	fmt.Printf("  Amount(): %d (dollars - loses decimal!)\n", m3.Amount())
	fmt.Printf("  String(): %s\n\n", m3)

	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("WHEN TO USE WHICH:")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println()
	fmt.Println("Use Minor():")
	fmt.Println("  ✓ Storing in database (precise, no decimals)")
	fmt.Println("  ✓ Exact arithmetic operations")
	fmt.Println("  ✓ Comparing exact amounts")
	fmt.Println("  ✓ Serialization/deserialization")
	fmt.Println()
	fmt.Println("Use Amount():")
	fmt.Println("  ✓ When you ONLY need the whole dollar amount")
	fmt.Println("  ✓ Quick integer calculations (use with caution)")
	fmt.Println("  ⚠️  WARNING: Loses decimal/fractional part!")
	fmt.Println()
	fmt.Println("Use String() or formatting:")
	fmt.Println("  ✓ Display to users")
	fmt.Println("  ✓ Reports and UI")
	fmt.Println("  ✓ Logging")
	fmt.Println()
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("RECOMMENDATION:")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Println("• Database: Store Minor() as INTEGER/BIGINT")
	fmt.Println("• Display: Use String() or custom formatting")
	fmt.Println("• Avoid Amount() unless you specifically need whole units")
}
