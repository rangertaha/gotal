// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Runs all indicators of a group and prints their last value. Without an
// argument it lists the groups.
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/rangertaha/gotal"
	"github.com/rangertaha/gotal/io"
)

func main() {
	if len(os.Args) < 2 {
		for _, g := range gotal.Groups() {
			fmt.Printf("%-14s %3d indicators\n", g, len(gotal.Group(g)))
		}
		return
	}
	for _, id := range gotal.Group(os.Args[1]) {
		prices, err := io.Read("examples/prices.csv")
		if err != nil {
			log.Fatal(err)
		}
		if _, err := gotal.Get(id)(prices); err != nil {
			fmt.Println(err)
			continue
		}
		for _, name := range prices.Fields().Names() {
			fmt.Printf("%-24s %14.4f\n", name, prices.Fields().Get(name).Last())
		}
	}
}
