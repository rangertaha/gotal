// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators

import (
	"math"
	"slices"

	"github.com/rangertaha/gotal/internal/talib"
)

// The functions here fit the common signatures of package talib to Def.Run.

func real(fn func([]float64) []float64) func(args) outputs {
	return func(a args) outputs { return outputs{"": fn(a.series("source"))} }
}

func period(fn func([]float64, int) []float64) func(args) outputs {
	return func(a args) outputs { return outputs{"": fn(a.series("source"), a.int("period"))} }
}

func two(fn func(x, y []float64) []float64) func(args) outputs {
	return func(a args) outputs { return outputs{"": fn(a.series("source1"), a.series("source2"))} }
}

func twoPeriod(fn func(x, y []float64, p int) []float64) func(args) outputs {
	return func(a args) outputs {
		return outputs{"": fn(a.series("source1"), a.series("source2"), a.int("period"))}
	}
}

func hl(fn func(h, l []float64) []float64) func(args) outputs {
	return func(a args) outputs { return outputs{"": fn(a.series("high"), a.series("low"))} }
}

func hlPeriod(fn func(h, l []float64, p int) []float64) func(args) outputs {
	return func(a args) outputs {
		return outputs{"": fn(a.series("high"), a.series("low"), a.int("period"))}
	}
}

func hlc(fn func(h, l, c []float64) []float64) func(args) outputs {
	return func(a args) outputs {
		return outputs{"": fn(a.series("high"), a.series("low"), a.series("close"))}
	}
}

func hlcPeriod(fn func(h, l, c []float64, p int) []float64) func(args) outputs {
	return func(a args) outputs {
		return outputs{"": fn(a.series("high"), a.series("low"), a.series("close"), a.int("period"))}
	}
}

func ohlc(fn func(o, h, l, c []float64) []float64) func(args) outputs {
	return func(a args) outputs {
		return outputs{"": fn(a.series("open"), a.series("high"), a.series("low"), a.series("close"))}
	}
}

func hlcv(fn func(h, l, c, v []float64) []float64) func(args) outputs {
	return func(a args) outputs {
		return outputs{"": fn(a.series("high"), a.series("low"), a.series("close"), a.series("volume"))}
	}
}

func hlcvPeriod(fn func(h, l, c, v []float64, p int) []float64) func(args) outputs {
	return func(a args) outputs {
		return outputs{"": fn(a.series("high"), a.series("low"), a.series("close"), a.series("volume"), a.int("period"))}
	}
}

func pattern(fn func(o, h, l, c []float64) []int) func(args) outputs {
	return ohlc(func(o, h, l, c []float64) []float64 { return floats(fn(o, h, l, c)) })
}

func floats(x []int) []float64 {
	out := make([]float64, len(x))
	for i, v := range x {
		out[i] = float64(v)
	}
	return out
}

func ema(a args) outputs {
	p := a.int("period")
	return outputs{"": talib.EMAAlphaFn(a.series("source"), p, emaAlpha(p, a.float("alpha")))}
}

// emaAlpha is alpha, or the default of the period when it is 0.
func emaAlpha(period int, alpha float64) float64 {
	if alpha > 0 {
		return alpha
	}
	return 2 / float64(period+1)
}

func nans(n int) []float64 {
	out := make([]float64, n)
	for i := range out {
		out[i] = math.NaN()
	}
	return out
}

func garch(close []float64, iterations int) outputs {
	r := talib.GARCH11(close, iterations)
	if len(r.Variance) == 0 {
		return outputs{"": nans(len(close)), "variance": nans(len(close))}
	}
	// The first bar has no return.
	return outputs{"": append(nans(1), r.StdDev...), "variance": append(nans(1), r.Variance...)}
}

func bsts(x []float64, iterations int) outputs {
	r := talib.BSTS(x, iterations)
	if len(r.LevelSeries) == 0 {
		return outputs{"level": nans(len(x)), "slope": nans(len(x))}
	}
	return outputs{"level": r.LevelSeries, "slope": r.SlopeSeries}
}

func hmm(close []float64, states, iterations int) outputs {
	out := nans(len(close))
	if len(close) < max(10, 2*states) {
		return outputs{"": out}
	}
	returns := make([]float64, len(close)-1)
	for i := range returns {
		if close[i] > 0 && close[i+1] > 0 {
			returns[i] = math.Log(close[i+1] / close[i])
		}
	}
	r := talib.HMM(returns, states, iterations, 1e-6)
	if len(r.States) != len(returns) {
		return outputs{"": out}
	}
	order := make([]int, len(r.Means))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int {
		switch {
		case r.Means[a] < r.Means[b]:
			return -1
		case r.Means[a] > r.Means[b]:
			return 1
		}
		return 0
	})
	for i, s := range r.States {
		out[i+1] = float64(slices.Index(order, s))
	}
	return outputs{"": out}
}
