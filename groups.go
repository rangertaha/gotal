// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package gotal

import "github.com/rangertaha/gotal/internal/indicators"

// The functions here run a whole group of indicators and add their fields to
// ts. Indicators that need a field ts doesn't have, like the volume, are left
// out. An option is used by the indicators that have it. A wrong value is an
// error, and so is an option none of them has.

// Overlap runs all moving averages, bands and other indicators drawn over the price.
func Overlap(ts TimeSeries, opts ...ConfigOption) (TimeSeries, error) {
	return indicators.Run(ts, indicators.Group(indicators.OVERLAP), opts...)
}

// Momentum runs all momentum indicators.
func Momentum(ts TimeSeries, opts ...ConfigOption) (TimeSeries, error) {
	return indicators.Run(ts, indicators.Group(indicators.MOMENTUM), opts...)
}

// Trend runs all trend indicators.
func Trend(ts TimeSeries, opts ...ConfigOption) (TimeSeries, error) {
	return indicators.Run(ts, indicators.Group(indicators.TREND), opts...)
}

// Volatility runs all volatility indicators.
func Volatility(ts TimeSeries, opts ...ConfigOption) (TimeSeries, error) {
	return indicators.Run(ts, indicators.Group(indicators.VOLATILITY), opts...)
}

// Volume runs all volume indicators.
func Volume(ts TimeSeries, opts ...ConfigOption) (TimeSeries, error) {
	return indicators.Run(ts, indicators.Group(indicators.VOLUME), opts...)
}

// Cycle runs all cycle indicators.
func Cycle(ts TimeSeries, opts ...ConfigOption) (TimeSeries, error) {
	return indicators.Run(ts, indicators.Group(indicators.CYCLE), opts...)
}

// Pattern runs all candlestick patterns. Values are 100 for bullish, -100 for
// bearish and 0 for none.
func Pattern(ts TimeSeries, opts ...ConfigOption) (TimeSeries, error) {
	return indicators.Run(ts, indicators.Group(indicators.PATTERN), opts...)
}

// Price runs all price transforms.
func Price(ts TimeSeries, opts ...ConfigOption) (TimeSeries, error) {
	return indicators.Run(ts, indicators.Group(indicators.PRICE), opts...)
}

// Statistic runs all statistic functions.
func Statistic(ts TimeSeries, opts ...ConfigOption) (TimeSeries, error) {
	return indicators.Run(ts, indicators.Group(indicators.STATISTIC), opts...)
}

// MathOps runs all math operators.
func MathOps(ts TimeSeries, opts ...ConfigOption) (TimeSeries, error) {
	return indicators.Run(ts, indicators.Group(indicators.MATHOP), opts...)
}

// MathTransforms runs all math transforms.
func MathTransforms(ts TimeSeries, opts ...ConfigOption) (TimeSeries, error) {
	return indicators.Run(ts, indicators.Group(indicators.MATHTRANSFORM), opts...)
}

// Signal runs all buy and sell signals. Values are 100 for buy, -100 for sell and 0.
func Signal(ts TimeSeries, opts ...ConfigOption) (TimeSeries, error) {
	return indicators.Run(ts, indicators.Group(indicators.SIGNAL), opts...)
}

// RunAll runs all indicators.
func RunAll(ts TimeSeries, opts ...ConfigOption) (TimeSeries, error) {
	return indicators.Run(ts, indicators.All(), opts...)
}

// Group returns the ids of the indicators in a group, sorted. See Groups.
func Group(name string) []string { return indicators.Group(indicators.GroupType(name)) }

// Groups returns the names of all groups.
func Groups() []string {
	names := make([]string, len(indicators.Groups))
	for i, g := range indicators.Groups {
		names[i] = string(g)
	}
	return names
}
