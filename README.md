# money

`github.com/oarkflow/money` is a fixed-point Go money package for application code that needs deterministic monetary arithmetic, strict parsing, currency-aware operations, FX conversion, formatting, tax/fee helpers, SQL/JSON/text serialization, and tamper-evident ledger primitives.

This package is designed to be safe as a **money value library**. It is not, by itself, a PCI/SOC/IFRS/GAAP compliance certificate. Regulated financial compliance also requires controls around storage, access, audit, deployment, key management, reconciliation, monitoring, and operating procedures.

## Current quality gates

```bash
go test ./...
go test -race ./...
go vet ./...
go test -bench=. -benchmem
```

The repository is kept buildable with `go test ./...`. Demo files under `examples/` use `//go:build ignore` so each can be run individually without breaking package-wide tests.

## Core guarantees

- Stores money as signed `int64` minor units, never as float storage.
- Currency-aware arithmetic rejects mismatched currency/scale.
- Strict parser rejects silent precision loss, invalid code, invalid decimals, malformed amounts, and overflow.
- Currency registry can be frozen after startup to protect reference data from runtime mutation.
- FX conversion normalizes source currency decimals, target currency decimals, and rate precision.
- Checked constructors are available for error-returning production paths.
- SQL/text serialization uses a canonical storage format: `CODE amount`, for example `USD 100.50`.
- JSON serialization uses safe `encoding/json` quoting.
- Tax, fee, ratio, allocation, average, and split preserve totals and use overflow-aware arithmetic.
- Wallet totals fail when FX is required but missing; they do not silently skip balances.
- Includes both a lightweight hash-chain ledger and a balanced double-entry journal ledger primitive.

## Installation

```bash
go get github.com/oarkflow/money
```

## Creating money

```go
usd := money.MustCurrency("USD")

m1 := money.NewFromMinor(12345, usd)       // USD 123.45
m2 := money.New(100, usd)                  // USD 100.00
m3, err := money.NewChecked(100, usd)      // error-returning constructor
m4, err := money.Parse("USD 123.45")       // strict canonical parser
m5, err := money.Parse("123.45", usd)      // strict parser with explicit currency
_ = m1
_ = m2
_ = m3
_ = m4
_ = m5
_ = err
```

For audited paths, prefer `NewChecked`, `NewFromMinorChecked`, `Parse`, `MulRatio`, and `PercentBPS`. The `NewFromFloat` and `Percent(float64)` APIs remain for compatibility but should be avoided for settlement, accounting, and ledger posting.

## Arithmetic

```go
usd := money.MustCurrency("USD")
a := money.NewFromMinor(10000, usd)
b := money.NewFromMinor(2500, usd)

sum, err := a.Add(b)             // USD 125.00
diff, err := a.Sub(b)            // USD 75.00
mul, err := a.Mul(2)             // USD 200.00
ratio, err := a.MulRatio(1, 3, money.HALF_EVEN)
tax, err := a.PercentBPS(1250, money.HALF_UP) // 12.50%

_ = sum
_ = diff
_ = mul
_ = ratio
_ = tax
_ = err
```

## Canonical storage and SQL round-trip

```go
usd := money.MustCurrency("USD")
m := money.NewFromMinor(10050, usd)

fmt.Println(m.Canonical()) // USD 100.50

value, err := m.Value() // database/sql driver.Value: "USD 100.50"
var scanned money.Money
err = scanned.Scan(value)
```

Use separate database columns for large financial systems when possible:

```sql
currency_code CHAR(3) NOT NULL,
minor_amount  BIGINT  NOT NULL,
scale         SMALLINT NOT NULL
```

The canonical string format is provided for simple SQL driver compatibility.

## Strict parsing

```go
_, err := money.Parse("USD 1.999") // ErrInvalidFormat for USD, because USD has 2 decimals
_, err = money.Parse("JPY 1.1")     // ErrInvalidFormat, because JPY has 0 decimals
```

The parser does not silently truncate or infer ambiguous symbols. Symbol parsing is supported by `ParseMoney`, but canonical code-based parsing is recommended for storage, APIs, and ledgers.

## FX conversion

```go
usd := money.MustCurrency("USD")
jpy := money.MustCurrency("JPY")
amount := money.New(100, usd) // USD 100.00

rate, err := money.NewFXRate(usd, jpy, 1500000, 4, time.Now()) // 150.0000 JPY/USD
converted, err := money.ConvertFX(amount, rate, money.HALF_UP)

fmt.Println(converted.Canonical()) // JPY 15000
```

The conversion formula is:

```text
target_minor = round(source_minor * rate * 10^target_decimals / (10^source_decimals * 10^rate_precision))
```

## Tax, fees, split, allocation

```go
usd := money.MustCurrency("USD")
net := money.NewFromMinor(10000, usd)

result, err := net.ApplyTax(money.Tax{
    Name:     "VAT",
    Rate:     2000, // 20.00%, basis points
    Type:     money.TaxExclusive,
    Rounding: money.HALF_UP,
})

parts, err := net.Split(3)
allocated, err := net.Allocate([]int64{50, 30, 20})

_ = result
_ = parts
_ = allocated
_ = err
```

## Wallet totals

```go
store := money.NewFXRateStore()
_ = store.SetRate(money.FXRate{From: money.USD, To: money.EUR, Rate: 9200, Precision: 4, Timestamp: time.Now()})

w := money.NewWallet(store)
_ = w.Add(money.New(100, money.USD))
total, err := w.TotalIn(money.EUR, money.HALF_UP)
```

If a non-target currency balance exists and the wallet has no FX store/rate, `TotalIn` returns `ErrInvalidFXPath` instead of returning a partial total.

## Double-entry journal ledger

```go
usd := money.MustCurrency("USD")
ledger := money.NewJournalLedger()

entry, err := ledger.Append(money.JournalEntry{
    ID:          "txn-1",
    Timestamp:   time.Now().UTC(),
    Description: "cash sale",
    Postings: []money.Posting{
        {AccountID: "cash", Side: money.Debit, Amount: money.NewFromMinor(10000, usd)},
        {AccountID: "revenue", Side: money.Credit, Amount: money.NewFromMinor(10000, usd)},
    },
})

ok := money.VerifyJournalChain([]money.JournalEntry{entry})
_ = err
_ = ok
```

The journal primitive validates per-currency debit/credit balance and seals entries into a hash chain. Production systems should persist entries in append-only storage, enforce authorization, store actor/source metadata, and reconcile derived balances from postings.

## Rounding modes

- `HALF_UP`
- `HALF_DOWN`
- `HALF_EVEN`
- `UP`
- `DOWN`
- `TRUNC`

## Production notes

Recommended use for real systems:

1. Store `currency_code`, `minor_amount`, and `scale` as separate columns for critical ledgers.
2. Use canonical string format only where a single SQL driver value is needed.
3. Use checked constructors and strict parsing at boundaries.
4. Use basis points or ratios instead of `float64` rates for audited money flows.
5. Treat FX rates as versioned reference data with timestamp, source, and approval metadata.
6. Treat tax results as calculations, not jurisdictional compliance by themselves.
7. Derive balances from immutable double-entry postings, not only wallet state.
8. Freeze the currency registry after startup when currency reference data must be immutable.
9. Add application-level idempotency, authorization, observability, and reconciliation.

## License

Add your project license before publishing externally.
