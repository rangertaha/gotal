// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package ticker

import (
	"math"
	"slices"

	"gonum.org/v1/gonum/floats"
	"gonum.org/v1/gonum/stat"
)

// vector implements gotal.Vector. The statistics leave out NaN, which the bars
// before an indicator has enough data have. They are NaN without any value.
type vector []float64

func (v vector) Values() []float64 { return v }

// valid returns the values that aren't NaN, with their weights.
func (v vector) valid(weights []float64) (x, w []float64) {
	for i, f := range v {
		if math.IsNaN(f) {
			continue
		}
		x = append(x, f)
		if weights != nil {
			w = append(w, weights[i])
		}
	}
	return x, w
}

func (v vector) reduce(fn func([]float64) float64) float64 {
	x, _ := v.valid(nil)
	if len(x) == 0 {
		return math.NaN()
	}
	return fn(x)
}

func (v vector) Sum() float64   { return v.reduce(floats.Sum) }
func (v vector) Min() float64   { return v.reduce(floats.Min) }
func (v vector) Max() float64   { return v.reduce(floats.Max) }
func (v vector) Range() float64 { return v.Max() - v.Min() }

func (v vector) Mean() float64 {
	return v.reduce(func(x []float64) float64 { return stat.Mean(x, nil) })
}

// Norm returns the L-norm: 1 is the sum of the absolute values, 2 the Euclidean length.
func (v vector) Norm(l float64) float64 {
	return v.reduce(func(x []float64) float64 { return floats.Norm(x, l) })
}

// First returns the first value, which is often NaN for an indicator.
func (v vector) First() float64 {
	if len(v) == 0 {
		return math.NaN()
	}
	return v[0]
}

// Last returns the last value.
func (v vector) Last() float64 {
	if len(v) == 0 {
		return math.NaN()
	}
	return v[len(v)-1]
}

// StdDev returns the sample standard deviation. Weights are optional, there
// must be one for every value.
func (v vector) StdDev(weights ...float64) float64 { return math.Sqrt(v.Variance(weights...)) }

// Variance returns the sample variance.
func (v vector) Variance(weights ...float64) float64 {
	x, w := v.valid(weights)
	return stat.Variance(x, w)
}

// Quantile returns the value that a share p of the values is at or below. The
// weights can be nil.
func (v vector) Quantile(p float64, c stat.CumulantKind, weights []float64) float64 {
	x, w := v.valid(weights)
	if len(x) == 0 {
		return math.NaN()
	}
	if w == nil {
		slices.Sort(x)
	} else {
		stat.SortWeighted(x, w)
	}
	return stat.Quantile(p, c, x, w)
}
