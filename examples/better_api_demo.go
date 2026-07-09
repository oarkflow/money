//go:build ignore

package main

import (
	"fmt"

	"github.com/oarkflow/money"
)

func main() {
	usd := money.RegisterCurrency("USD", 2)

	m := money.NewFromFloat(100.50, usd)

	fmt.Println("For $100.50:")
	fmt.Println()

	fmt.Printf("Minor():   %d   ← Use for DB storage (exact)\n", m.Minor())
	fmt.Printf("Float64(): %.2f ← Use for calculations/display with decimals\n", m.Float64())
	fmt.Printf("String():  %s   ← Use for UI display (formatted)\n", m)
	fmt.Printf("Amount():  %d     ← ⚠️ DANGEROUS: Loses .50!\n", m.Amount())

	fmt.Println("\n" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=")
	fmt.Println("RECOMMENDATIONS:")
	fmt.Println("=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=" + "=")
	fmt.Println()
	fmt.Println("✅ DO USE:")
	fmt.Println("   • Minor() → for database, APIs, exact storage")
	fmt.Println("   • Float64() → for calculations needing decimals")
	fmt.Println("   • String() → for display to users")
	fmt.Println()
	fmt.Println("❌ AVOID:")
	fmt.Println("   • Amount() → unless you specifically want truncation")
	fmt.Println()

	// Real-world examples
	fmt.Println("REAL-WORLD EXAMPLES:")
	fmt.Println()

	// Database storage
	fmt.Println("1. Storing in database:")
	fmt.Printf("   INSERT INTO transactions (amount) VALUES (%d)\n", m.Minor())
	fmt.Println()

	// Display
	fmt.Println("2. Displaying to user:")
	fmt.Printf("   Total: $%s\n", m)
	fmt.Println()

	// Calculation
	fmt.Println("3. Calculating 10% tax:")
	tax := m.Percent(10, money.HALF_UP)
	total, _ := m.Add(tax)
	fmt.Printf("   Amount:  $%.2f\n", m.Float64())
	fmt.Printf("   Tax:     $%.2f\n", tax.Float64())
	fmt.Printf("   Total:   $%.2f\n", total.Float64())
	fmt.Println()

	// The ONLY valid use of Amount()
	fmt.Println("4. Valid use of Amount() - checking if >= $100:")
	if m.Amount() >= 100 {
		fmt.Println("   ✓ Qualifies for free shipping (amount >= $100)")
	}
}
