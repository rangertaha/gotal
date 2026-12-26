// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Draws prices with their Bollinger Bands.
package main

import (
	"log"

	"github.com/rangertaha/gotal"
	"github.com/rangertaha/gotal/io"
)

func main() {
	prices, err := io.Read("examples/prices.csv")
	if err != nil {
		log.Fatal(err)
	}
	if _, err := gotal.BBANDS(prices, gotal.With("period", 20)); err != nil {
		log.Fatal(err)
	}
	if err := prices.Plot("close", "bbands_upper", "bbands_middle", "bbands_lower").Save("bbands.png", 10, 5); err != nil {
		log.Fatal(err)
	}
}
