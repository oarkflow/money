//go:build ignore

package main

// Adding extended examples: VAT cascades and FX triangulation edge cases

import (
	"fmt"
	"log"

	"github.com/oarkflow/money"
)

func main() {
	// Using typed currency constants (recommended)
	usd := money.USD
	eur := money.EUR

	// Or using the old way with MustCurrency
	// usd := money.MustCurrency("USD")
	// eur := money.MustCurrency("EUR")

	// Simple money creation and formatting
	m := money.NewFromMinor(12345, usd) // $123.45
	fmt.Println("Default format:", m.Format())
	fmt.Println("Formatted (en_US):", m.Format(money.WithLocale(money.LocaleEnUS)))
	fmt.Println("Formatted (en_US, no symbol):", m.Format(money.WithLocale(money.LocaleEnUS), money.WithoutSymbol()))
	fmt.Println("Formatted (en_US, no grouping):", m.Format(money.WithLocale(money.LocaleEnUS), money.WithoutComma()))
	fmt.Println("Formatted (en_US, no symbol, no grouping):", m.Format(money.WithLocale(money.LocaleEnUS), money.WithoutSymbol(), money.WithoutComma()))
	fmt.Println("Formatted (de_DE):", m.Format(money.WithLocale(money.LocaleDeDE)))
	fmt.Println("Formatted (fr_FR):", m.Format(money.WithLocale(money.LocaleFrFR)))

	// Parsing (explicit country-prefixed symbol to avoid ambiguity)
	p, err := money.ParseMoney("US$123.45")
	if err != nil {
		log.Fatal("parse failed:", err)
	}
	fmt.Println("Parsed equals original:", p.Equals(m))

	// VAT group example (15% + 2.5% cascading)
	vg, err := money.VATGroupFromSteps(
		money.VATStep{Rate: 1500}, // 15% exclusive
		money.VATStep{Rate: 250, Cascade: true},
	)
	if err != nil {
		log.Fatal(err)
	}
	// Capture individual tax steps (no allocations)
	traceBuf := make([]money.Money, vg.Len())
	writer := money.NewSliceWriter(traceBuf)
	gross, err := vg.Apply(m, money.HALF_UP, writer)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Gross after VAT:", gross.Format(money.WithLocale(money.LocaleEnUS)))
	for i, step := range writer.Slice() {
		fmt.Printf("  Step %d tax: %s\n", i+1, step.Format(money.WithLocale(money.LocaleEnUS)))
	}

	// FX triangulation example & edge cases
	gbp := money.GBP // Using typed currency constant
	// Case A: normal triangulation (USD->GBP->EUR)
	r1 := money.FXRate{From: usd, To: gbp, Rate: 7200, Precision: 4}  // 0.7200
	r2 := money.FXRate{From: gbp, To: eur, Rate: 11800, Precision: 4} // 1.1800
	converted, err := money.TriangulateFX(m, r1, r2, money.HALF_UP)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Triangulated: %s (%s)\n", converted.Format(money.WithLocale(money.LocaleEnUS)), converted.Currency().Code)

	// Case B: composing rates with trailing zeros (normalization)
	rA := money.FXRate{From: usd, To: gbp, Rate: 1234500, Precision: 4} // 123.4500
	rB := money.FXRate{From: gbp, To: eur, Rate: 1000000, Precision: 4} // 1.0000
	t, err := money.NewFXTriangle(rA, rB)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Composed direct rate: %d (precision %d)\n", t.Direct.Rate, t.Direct.Precision)

	// Case C: zero-rate legs (invalid to convert) -- demonstrate safe behavior
	rZero := money.FXRate{From: usd, To: gbp, Rate: 0, Precision: 0}
	tz, _ := money.NewFXTriangle(rZero, rB)
	if tz.Direct.Rate == 0 {
		fmt.Println("Direct composed rate is zero: conversion would be invalid — caller must handle this case")
	}

	// Ledger example
	led := money.NewLedger()
	next, entry := led.Append(m, []byte("order #1"))
	_ = next
	fmt.Printf("Appended ledger seq=%d hash=%x...\n", entry.Seq, entry.Hash[:6])

	// Protobuf roundtrip
	payload := m.MarshalProto()
	var m2 money.Money
	if err := m2.UnmarshalProto(payload); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Proto roundtrip equals:", m2.Equals(m))

	// FlatBuffer marshal (size)
	buf, err := m.MarshalFlatBuffer()
	if err == nil {
		fmt.Println("FlatBuffer size:", len(buf))
	}
}
