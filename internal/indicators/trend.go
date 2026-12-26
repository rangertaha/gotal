// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators

import "github.com/rangertaha/gotal/internal/talib"

func init() {
	add(TREND,
		Def{
			ID: "CSI", Doc: "Commodity Selection Index (simplified): scalar * ADXR(period) * ATR(period). Use scalar to apply Wilder's V/√M / (150 + COMM) externally.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}, {"scalar", 1.0}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p := a.int("period")
				s := a.float("scalar")
				out := talib.CSIFn(h, l, c, p, s)
				return outputs{"": out}
			},
		},
		Def{
			ID: "DECAY", Doc: "Linear decay: out[i] = max(real[i], out[i-1] - 1/period, 0). Useful for fading triggers.",
			Series: []string{"source"},
			Params: []Param{{"period", 5}},
			Run:    period(talib.DECAYFn),
		},
		Def{
			ID: "DECREASING", Doc: "Boolean (1/0) — close[i] < close[i-period].",
			Series: []string{"source"},
			Params: []Param{{"period", 1}},
			Run:    period(talib.DECREASINGFn),
		},
		Def{
			ID: "FRACTAL", Doc: "Bill Williams Fractals. Returns up and down, 1 for the middle bar of a 5 bar fractal and 0 for others. It is only known two bars later, so there is no value for the last two bars or for live ticks.",
			Series: []string{"high", "low"},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				up, dn := talib.FRACTALFn(h, l)
				return outputs{"up": up, "down": dn}
			},
		},
		Def{
			ID: "INCREASING", Doc: "Boolean (1/0) — close[i] > close[i-period].",
			Series: []string{"source"},
			Params: []Param{{"period", 1}},
			Run:    period(talib.INCREASINGFn),
		},
		Def{
			ID: "TRENDSCORE", Doc: "Sum over the last `period` bars of sign(Δclose). Range [-period, +period].",
			Series: []string{"source"},
			Params: []Param{{"period", 14}},
			Run:    period(talib.TRENDSCOREFn),
		},
		Def{
			ID: "TTMTREND", Doc: "TTM Trend bar: +1 if close > SMA((H+L)/2, period), else -1.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 6}},
			Run:    hlcPeriod(talib.TTMTRENDFn),
		},
		Def{
			ID: "VHF", Doc: "Vertical Horizontal Filter: (HHV(close,p) - LLV(close,p)) / SUM(|Δclose|, p).",
			Series: []string{"source"},
			Params: []Param{{"period", 28}},
			Run:    period(talib.VHFFn),
		},
	)
}
