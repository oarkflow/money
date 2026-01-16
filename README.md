# Money

A robust, production-ready Go library for handling monetary values with precision, following Martin Fowler's Money pattern. Features comprehensive currency support, type-safe locale formatting, and zero allocation operations.

## Features

- 💰 **Precise Calculations** - No floating-point errors, stores amounts as smallest unit (cents)
- 🌍 **45+ Locales** - Pre-configured formatting for Americas, Europe, Asia Pacific, Middle East & Africa
- 🔒 **Type-Safe Locales** - Compile-time checked locale constants
- ⚡ **Zero Allocations** - Optimized for high-performance applications
- 🎨 **Flexible Formatting** - Functional options pattern for customizable output
- 🔄 **Currency Conversion** - Built-in FX support with triangulation
- 📊 **VAT/Tax Calculations** - Multi-step cascading tax support
- 💾 **Serialization** - JSON, Protobuf, and FlatBuffer support
- 🧮 **Rounding Strategies** - Multiple rounding modes (HALF_UP, HALF_EVEN, etc.)
- 🔗 **Immutable** - All operations return new instances, preventing accidental mutations

## Installation

```bash
go get github.com/oarkflow/money
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/oarkflow/money"
)

func main() {
    // Using typed currency constants (recommended)
    usd := money.USD

    // Create money from minor units (cents)
    amount := money.NewFromMinor(12345, usd) // $123.45

    // Or using Currency methods
    amount2 := money.USD.NewFromMinor(12345) // $123.45
    amount3 := money.USD.New(123)             // $123.00
    amount4 := money.USD.NewFromFloat(123.45) // $123.45 (default HALF_UP rounding)

    // Format with default locale
    fmt.Println(amount.Format()) // $123.45

    // Format with specific locale
    fmt.Println(amount.Format(money.WithLocale(money.LocaleDeDE))) // 123,45 $

    // Format without symbol
    fmt.Println(amount.Format(money.WithoutSymbol())) // 123.45

    // Format without grouping (commas)
    fmt.Println(amount.Format(money.WithoutComma())) // $123.45

    // Combine options
    fmt.Println(amount.Format(
        money.WithLocale(money.LocaleEnUS),
        money.WithoutSymbol(),
        money.WithoutComma(),
    )) // 12345.67
}
```

## Complete Examples

### Basic Operations

```go
package main

import (
    "fmt"
    "github.com/oarkflow/money"
)

func main() {
    // Using typed currency constant
    usd := money.USD

    // Create money
    m1 := money.USD.NewFromMinor(10000)    // $100.00
    m2 := money.USD.NewFromMinor(2500)     // $25.00
    m3 := money.USD.New(50)                // $50.00
    m4 := money.USD.NewFromFloat(123.45)   // $123.45 (default rounding)
    m5 := money.USD.NewFromFloat(123.456, money.HALF_EVEN) // $123.46 (explicit rounding)

    // Arithmetic operations (return Money, error)
    sum, _ := m1.Add(m2)      // $125.00
    diff, _ := m1.Sub(m2)     // $75.00
    product, _ := m1.Mul(2)   // $200.00
    quotient, _ := m1.Div(4)  // $25.00

    // Comparisons
    fmt.Println(m1.GreaterThan(m2))        // true
    fmt.Println(m1.Equals(m2))             // false

    // Check properties
    fmt.Println(m1.IsPositive())           // true
    fmt.Println(m1.IsZero())               // false

    // Get values
    fmt.Println(m1.Amount())               // 100 (major units)
    fmt.Println(m1.Minor())                // 10000 (minor units)
}
```

### Multi-Locale Formatting

```go
package main

import (
    "fmt"
    "github.com/oarkflow/money"
)

func main() {
    // Register currencies with symbols
    usd := money.MustCurrency("USD")
    inr := money.RegisterCurrencyFull("INR", "₹", "Indian Rupee", 2)
    eur := money.MustCurrency("EUR")

    amount := money.NewFromMinor(1234567, usd) // $12,345.67

    // Americas
    fmt.Println("US Format:", amount.Format(money.WithLocale(money.LocaleEnUS)))
    fmt.Println("Canada (FR):", amount.Format(money.WithLocale(money.LocaleFrCA)))
    fmt.Println("Brazil:", amount.Format(money.WithLocale(money.LocalePtBR)))

    // Europe
    fmt.Println("Germany:", amount.Format(money.WithLocale(money.LocaleDeDE)))
    fmt.Println("France:", amount.Format(money.WithLocale(money.LocaleFrFR)))
    fmt.Println("Switzerland:", amount.Format(money.WithLocale(money.LocaleDeCH)))

    // Asia Pacific
    inrAmount := money.NewFromMinor(9876543, inr) // ₹98,765.43
    fmt.Println("India:", inrAmount.Format(money.WithLocale(money.LocaleHiIN)))
    fmt.Println("Malaysia:", inrAmount.Format(money.WithLocale(money.LocaleMsMY)))
    fmt.Println("Japan:", amount.Format(money.WithLocale(money.LocaleJaJP)))

    // Functional Options - Combine as needed
    fmt.Println("No symbol:", amount.Format(money.WithoutSymbol()))
    fmt.Println("No commas:", amount.Format(money.WithoutComma()))
    fmt.Println("German, no symbol:", amount.Format(
        money.WithLocale(money.LocaleDeDE),
        money.WithoutSymbol(),
    ))
}
```

Output:
```
US Format: $12,345.67
Canada (FR): 12 345,67 $
Brazil: $ 12.345,67
Germany: 12.345,67 $
France: 12 345,67 $
Switzerland: $ 12'345.67
India: ₹98,765.43
Malaysia: RM98,765.43
Japan: $12,345.67
No symbol: 12,345.67
No commas: $12345.67
German, no symbol: 12345,67
```

### VAT/Tax Calculations

```go
package main

import (
    "fmt"
    "log"
    "github.com/oarkflow/money"
)

func main() {
    usd := money.MustCurrency("USD")
    netAmount := money.NewFromMinor(10000, usd) // $100.00

    // Create VAT group with multiple steps
    // 15% exclusive + 2.5% cascading
    vatGroup, err := money.VATGroupFromSteps(
        money.VATStep{Rate: 1500},              // 15.00%
        money.VATStep{Rate: 250, Cascade: true}, // 2.5% on top
    )
    if err != nil {
        log.Fatal(err)
    }

    // Apply VAT and capture individual steps
    traceBuf := make([]money.Money, vatGroup.Len())
    writer := money.NewSliceWriter(traceBuf)

    grossAmount, err := vatGroup.Apply(netAmount, money.HALF_UP, writer)
    if err != nil {
        log.Fatal(err)
    }

    fmt.Printf("Net Amount: %s\n", netAmount.Format())
    for i, step := range writer.Slice() {
        fmt.Printf("  Tax Step %d: %s\n", i+1, step.Format())
    }
    fmt.Printf("Gross Amount: %s\n", grossAmount.Format())
}
```

Output:
```
Net Amount: $100.00
  Tax Step 1: $15.00
  Tax Step 2: $2.88
Gross Amount: $117.88
```

### Currency Conversion

```go
package main

import (
    "fmt"
    "log"
    "github.com/oarkflow/money"
)

func main() {
    usd := money.MustCurrency("USD")
    eur := money.MustCurrency("EUR")
    gbp := money.RegisterCurrency("GBP", 2)

    amount := money.NewFromMinor(10000, usd) // $100.00

    // Direct conversion
    rate := money.FXRate{From: usd, To: eur, Rate: 9200, Precision: 4} // 0.9200
    converted, err := money.ConvertFX(amount, rate, money.HALF_UP)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Direct: %s -> %s\n", amount.Format(), converted.Format())

    // Triangulation through intermediate currency
    r1 := money.FXRate{From: usd, To: gbp, Rate: 7500, Precision: 4}  // 0.7500
    r2 := money.FXRate{From: gbp, To: eur, Rate: 11800, Precision: 4} // 1.1800
    triangulated, err := money.TriangulateFX(amount, r1, r2, money.HALF_UP)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Triangulated: %s -> %s\n", amount.Format(), triangulated.Format())
}
```

### Parsing Money

```go
package main

import (
    "fmt"
    "log"
    "github.com/oarkflow/money"
)

func main() {
    // Parse with explicit country-prefixed symbol
    m1, err := money.ParseMoney("US$123.45")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(m1.Format()) // $123.45

    // Parse with currency code
    m2, err := money.ParseMoney("EUR 1.234,56")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Println(m2.Format()) // €1,234.56
}
```

### Serialization

```go
package main

import (
    "encoding/json"
    "fmt"
    "log"
    "github.com/oarkflow/money"
)

func main() {
    usd := money.MustCurrency("USD")
    original := money.NewFromMinor(12345, usd)

    // JSON
    jsonData, err := json.Marshal(original)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("JSON: %s\n", jsonData)

    var fromJSON money.Money
    if err := json.Unmarshal(jsonData, &fromJSON); err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Parsed: %s\n", fromJSON.Format())

    // Protobuf
    protoData := original.MarshalProto()
    var fromProto money.Money
    if err := fromProto.UnmarshalProto(protoData); err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Proto roundtrip: %v\n", original.Equals(fromProto))

    // FlatBuffer
    fbData, err := original.MarshalFlatBuffer()
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("FlatBuffer size: %d bytes\n", len(fbData))
}
```

## Available Locales

### Americas
`LocaleEnUS`, `LocaleEnCA`, `LocaleFrCA`, `LocaleEsMX`, `LocalePtBR`, `LocaleEsAR`, `LocaleEsCL`, `LocaleEsCO`

### Europe
`LocaleEnGB`, `LocaleDeDE`, `LocaleFrFR`, `LocaleEsES`, `LocaleItIT`, `LocaleNlNL`, `LocaleSvSE`, `LocaleNoNO`, `LocaleDaDK`, `LocaleFiFI`, `LocalePlPL`, `LocaleRuRU`, `LocaleTrTR`, `LocaleDeCH`, `LocaleFrCH`, `LocaleItCH`

### Asia Pacific
`LocaleJaJP`, `LocaleZhCN`, `LocaleZhHK`, `LocaleZhTW`, `LocaleKoKR`, `LocaleHiIN`, `LocaleMsMY`, `LocaleNeNP`, `LocaleThTH`, `LocaleIdID`, `LocaleViVN`, `LocaleFilPH`, `LocaleEnSG`, `LocaleEnAU`, `LocaleEnNZ`

### Middle East & Africa
`LocaleArSA`, `LocaleArAE`, `LocaleHeIL`, `LocaleEnZA`

## Format Options

### Functional Options Pattern

The library uses functional options for flexible, type-safe formatting:

```go
// WithLocale(locale Locale) - Set specific locale
amount.Format(money.WithLocale(money.LocaleDeDE))

// WithoutSymbol() - Remove currency symbol
amount.Format(money.WithoutSymbol())

// WithoutComma() - Remove grouping separators
amount.Format(money.WithoutComma())

// Combine multiple options
amount.Format(
    money.WithLocale(money.LocaleFrFR),
    money.WithoutSymbol(),
    money.WithoutComma(),
)
```

### Default Behavior

When `Format()` is called without options, the locale is automatically selected based on the currency:
- USD → en_US
- EUR → de_DE
- GBP → en_GB
- INR → hi_IN
- JPY → ja_JP
- And more...

## Rounding Strategies

Available rounding modes:
- `HALF_UP` - Round half up (5 rounds up)
- `HALF_DOWN` - Round half down (5 rounds down)
- `HALF_EVEN` - Banker's rounding (round to nearest even)
- `UP` - Always round up
- `DOWN` - Always round down (truncate)
- `CEILING` - Round towards positive infinity
- `FLOOR` - Round towards negative infinity

```go
amount := money.NewFromMinor(12345, usd)
result := amount.Div(3, money.HALF_UP)
```

## Performance

Optimized for zero allocations in hot paths:
- Formatting operations: 0 allocs/op
- Arithmetic operations: 0 allocs/op
- Comparison operations: 0 allocs/op

```
BenchmarkFormat-8         5000000    240 ns/op    0 B/op    0 allocs/op
BenchmarkAdd-8          100000000     11 ns/op    0 B/op    0 allocs/op
BenchmarkMul-8          100000000     14 ns/op    0 B/op    0 allocs/op
```

## Advanced Features

### Ledger Append-Only Log
```go
led := money.NewLedger()
next, entry := led.Append(amount, []byte("order #1"))
fmt.Printf("Seq=%d Hash=%x\n", entry.Seq, entry.Hash)
```

### Wallet for Multi-Currency Management
```go
wallet := money.NewWallet()
wallet.Add(money.NewFromMinor(10000, usd))
wallet.Add(money.NewFromMinor(20000, eur))

balanceUSD := wallet.Balance(usd)
fmt.Println(balanceUSD.Format())
```

### Custom Format Options
```go
opts := money.FormatOptions{
    ShowSymbol:    true,
    UseAccounting: true, // Show negative as (123.45)
    GroupSep:      ",",
    DecimalSep:    ".",
    SymbolFirst:   true,
    SpaceAfterSym: false,
}
formatted := amount.FormatWith(opts)
```

## Error Handling

The library provides specific error types:
- `ErrCurrencyMismatch` - Mixing different currencies
- `ErrDivisionByZero` - Division by zero
- `ErrInvalidAmount` - Invalid amount value
- `ErrOverflow` - Arithmetic overflow
- `ErrInvalidCurrency` - Unknown currency
- `ErrInvalidFormat` - Parsing error

## Thread Safety

- Currency registration is thread-safe (uses sync.RWMutex)
- Money instances are immutable and safe for concurrent use
- All operations return new instances

## Best Practices

1. **Always use minor units** when creating Money instances to avoid floating-point errors
2. **Specify rounding mode** for division operations
3. **Use type-safe locales** instead of strings
4. **Handle errors** from parsing and conversion operations
5. **Register currencies once** at application startup
6. **Use functional options** for readable, maintainable formatting

## Contributing

Contributions are welcome! Please ensure:
- All tests pass: `go test ./...`
- Code is formatted: `go fmt ./...`
- Benchmarks show no performance regression

## License

This project is licensed under the MIT License.

## Credits

Based on Martin Fowler's Money pattern with production-grade enhancements for Go.
