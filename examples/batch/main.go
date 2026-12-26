// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Reads prices from a CSV file, adds a few indicators and saves the result.
package main

import (
	"fmt"
	"log"

	"github.com/rangertaha/gotal"
	"github.com/rangertaha/gotal/io"
)

func main() {
	prices, err := io.Read("examples/prices.csv")
	if err != nil {
		log.Fatal(err)
	}
	if _, err := gotal.RSI(prices, gotal.With("period", 14)); err != nil {
		log.Fatal(err)
	}
	if _, err := gotal.MACD(prices); err != nil {
		log.Fatal(err)
	}
	// Indicators can run on the output of other indicators.
	if _, err := gotal.SMA(prices, gotal.With("source", "rsi"), gotal.With("period", 5), gotal.With("name", "rsi_sma")); err != nil {
		log.Fatal(err)
	}
	for _, name := range prices.Fields().Names() {
		fmt.Printf("%-12s %8.3f\n", name, prices.Fields().Get(name).Last())
	}
	if err := prices.Save("indicators.csv"); err != nil {
		log.Fatal(err)
	}
}
