// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Runs two indicators on a stream of ticks, and stops at the first buy signal.
package main

import (
	"fmt"
	"log"

	"github.com/rangertaha/gotal/io"
	"github.com/rangertaha/gotal/stream"
)

func main() {
	live := io.CSV("examples/prices.csv").Stream()
	out := stream.Run(stream.Ema(live, 14, 0), "RSISIGNAL")

	for tick := range out.Ticks() {
		signals, _ := tick.Signals()
		if signals["rsisignal"] == 100 {
			fmt.Printf("%s buy, ema is %.2f\n", tick.Time().Format("2006-01-02"), signals["ema"])
			out.Close()
			break
		}
	}
	if err := out.Err(); err != nil {
		log.Fatal(err)
	}
}
