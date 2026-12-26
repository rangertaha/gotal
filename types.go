// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Package gotal has technical indicators for series of prices and for live
// ticks. Where TA-Lib has the same indicator, the values are the same.
//
// An indicator reads its input from the fields of a series, and adds its output
// as a new field:
//
//	prices, err := io.Read("prices.csv")
//	...
//	out, err := gotal.RSI(prices, gotal.With("period", 14))
//	...
//	fmt.Println(out.Fields().Get("rsi").Last())
//
// Bars before an indicator has enough data are NaN.
package gotal

import (
	"github.com/rangertaha/gotal/internal"
)

type (
	Configurator  = internal.Configurator
	ConfigOption  = internal.ConfigOption
	IndicatorFunc = internal.IndicatorFunc
	Indicator     = internal.Indicator
	Tick          = internal.Tick
	TimeSeries    = internal.TimeSeries
	Stream        = internal.Stream
	Plot          = internal.Plot
	Fields        = internal.Fields
	Tags          = internal.Tags
	Vector        = internal.Vector
)
