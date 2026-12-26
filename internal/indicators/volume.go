// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators

import "github.com/rangertaha/gotal/internal/talib"

func init() {
	add(VOLUME,
		Def{
			ID: "AD", Doc: "Chaikin A/D Line",
			Series: []string{"high", "low", "close", "volume"},
			Run:    hlcv(talib.ADFn),
		},
		Def{
			ID: "ADOSC", Doc: "Chaikin A/D Oscillator",
			Series: []string{"high", "low", "close", "volume"},
			Params: []Param{{"fast_period", 3}, {"slow_period", 10}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				v := a.series("volume")
				fp := a.int("fast_period")
				sp := a.int("slow_period")
				out := talib.ADOSCFn(h, l, c, v, fp, sp)
				return outputs{"": out}
			},
		},
		Def{
			ID: "ADPCT", Doc: "Period-over-period percent change of the AD line: 100 * (AD - AD[-p]) / |AD[-p]|.",
			Series: []string{"high", "low", "close", "volume"},
			Params: []Param{{"period", 10}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				v := a.series("volume")
				p := a.int("period")
				out := talib.ADPCTFn(h, l, c, v, p)
				return outputs{"": out}
			},
		},
		Def{
			ID: "ADSMOOTH", Doc: "EMA-smoothed Accumulation/Distribution line.",
			Series: []string{"high", "low", "close", "volume"},
			Params: []Param{{"period", 14}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				v := a.series("volume")
				p := a.int("period")
				out := talib.ADSMOOTHFn(h, l, c, v, p)
				return outputs{"": out}
			},
		},
		Def{
			ID: "ADZSCORE", Doc: "Rolling Z-score of the Accumulation/Distribution line.",
			Series: []string{"high", "low", "close", "volume"},
			Params: []Param{{"period", 30}},
			Run:    hlcvPeriod(talib.ADZSCOREFn),
		},
		Def{
			ID: "AOBV", Doc: "Accumulation OBV: fast/slow EMAs over OBV for crossover signals.",
			Series: []string{"source", "volume"},
			Params: []Param{{"fast_period", 4}, {"slow_period", 12}},
			Run: func(a args) outputs {
				c := a.series("source")
				v := a.series("volume")
				lo, sh := talib.AOBVFn(c, v,
					a.int("fast_period"),
					a.int("slow_period"),
				)
				return outputs{"long": lo, "short": sh}
			},
		},
		Def{
			ID: "CMF", Doc: "Chaikin Money Flow: SUM(money_flow_volume, p) / SUM(volume, p), where money_flow_volume = ((c-l)-(h-c))/(h-l) * volume.",
			Series: []string{"high", "low", "close", "volume"},
			Params: []Param{{"period", 20}},
			Run:    hlcvPeriod(talib.CMFFn),
		},
		Def{
			ID: "CMFSIGNAL", Doc: "Chaikin Money Flow with an EMA-smoothed signal line.",
			Series: []string{"high", "low", "close", "volume"},
			Params: []Param{{"period", 20}, {"signal_period", 9}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				vol := a.series("volume")
				cm, sig := talib.CMFSIGNALFn(h, l, c, vol,
					a.int("period"),
					a.int("signal_period"),
				)
				return outputs{"cmf": cm, "signal": sig}
			},
		},
		Def{
			ID: "CVD", Doc: "Cumulative Volume Delta (close-tick approximation): cumulative sign(close - prev_close) * volume.",
			Series: []string{"close", "volume"},
			Run: func(a args) outputs {
				c := a.series("close")
				v := a.series("volume")
				out := talib.CVDFn(c, v)
				return outputs{"": out}
			},
		},
		Def{
			ID: "EFI", Doc: "Elder's Force Index: EMA((c - c[-1]) * volume, period). Default period 13.",
			Series: []string{"close", "volume"},
			Params: []Param{{"period", 13}},
			Run: func(a args) outputs {
				c := a.series("close")
				v := a.series("volume")
				p := a.int("period")
				out := talib.EFIFn(c, v, p)
				return outputs{"": out}
			},
		},
		Def{
			ID: "EOM", Doc: "Ease of Movement: SMA( ((h+l)/2 - prev(h+l)/2) / ((volume/divisor)/(h-l)), period ).",
			Series: []string{"high", "low", "volume"},
			Params: []Param{{"period", 14}, {"divisor", 100000000.0}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				v := a.series("volume")
				p := a.int("period")
				div := a.float("divisor")
				if div == 0 {
					div = 100000000.0
				}
				out := talib.EOMFn(h, l, v, p, div)
				return outputs{"": out}
			},
		},
		Def{
			ID: "FVE", Doc: "Finite Volume Element: directional volume index using a STDDEV-based intraday cutoff.",
			Series: []string{"high", "low", "close", "volume"},
			Params: []Param{{"period", 22}, {"factor", 0.3}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				v := a.series("volume")
				p := a.int("period")
				f := a.float("factor")
				out := talib.FVEFn(h, l, c, v, p, f)
				return outputs{"": out}
			},
		},
		Def{
			ID: "KVO", Doc: "Klinger Volume Oscillator: EMA(volume_force, fast) - EMA(volume_force, slow). Returns kvo and an EMA-smoothed signal.",
			Series: []string{"high", "low", "close", "volume"},
			Params: []Param{{"fast_period", 34}, {"slow_period", 55}, {"signal_period", 13}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				v := a.series("volume")
				k, sig := talib.KVOFn(h, l, c, v,
					a.int("fast_period"),
					a.int("slow_period"),
					a.int("signal_period"),
				)
				return outputs{"": k, "signal": sig}
			},
		},
		Def{
			ID: "KVOPCT", Doc: "KVO normalised: 100 * KVO / SMA(|KVO|, slow_period). Comparable across instruments.",
			Series: []string{"high", "low", "close", "volume"},
			Params: []Param{{"fast_period", 34}, {"slow_period", 55}, {"signal_period", 13}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				v := a.series("volume")
				out := talib.KVOPCTFn(h, l, c, v,
					a.int("fast_period"),
					a.int("slow_period"),
					a.int("signal_period"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "MFISMOOTH", Doc: "EMA-smoothed Money Flow Index.",
			Series: []string{"high", "low", "close", "volume"},
			Params: []Param{{"mfi_period", 14}, {"smooth_period", 5}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				v := a.series("volume")
				mp := a.int("mfi_period")
				sp := a.int("smooth_period")
				out := talib.MFISMOOTHFn(h, l, c, v, mp, sp)
				return outputs{"": out}
			},
		},
		Def{
			ID: "MFV", Doc: "Per-bar Money Flow Volume: ((c-l) - (h-c)) / (h-l) * volume.",
			Series: []string{"high", "low", "close", "volume"},
			Run:    hlcv(talib.MFVFn),
		},
		Def{
			ID: "NVI", Doc: "Negative Volume Index. Starts at 1000; updates only on bars where volume falls vs the previous bar.",
			Series: []string{"close", "volume"},
			Run: func(a args) outputs {
				c := a.series("close")
				v := a.series("volume")
				out := talib.NVIFn(c, v)
				return outputs{"": out}
			},
		},
		Def{
			ID: "OBV", Doc: "On Balance Volume",
			Series: []string{"source", "volume"},
			Run: func(a args) outputs {
				v := a.series("source")
				vol := a.series("volume")
				out := talib.OBVFn(v, vol)
				return outputs{"": out}
			},
		},
		Def{
			ID: "OBVSIGNAL", Doc: "On-Balance Volume with an EMA-smoothed signal line.",
			Series: []string{"source", "volume"},
			Params: []Param{{"signal_period", 9}},
			Run: func(a args) outputs {
				c := a.series("source")
				v := a.series("volume")
				o, sig := talib.OBVSIGNALFn(c, v, a.int("signal_period"))
				return outputs{"obv": o, "signal": sig}
			},
		},
		Def{
			ID: "OBVSMOOTH", Doc: "EMA-smoothed On-Balance Volume.",
			Series: []string{"source", "volume"},
			Params: []Param{{"period", 21}},
			Run: func(a args) outputs {
				c := a.series("source")
				v := a.series("volume")
				p := a.int("period")
				out := talib.OBVSMOOTHFn(c, v, p)
				return outputs{"": out}
			},
		},
		Def{
			ID: "OBVZSCORE", Doc: "Rolling Z-score of On-Balance Volume.",
			Series: []string{"source", "volume"},
			Params: []Param{{"period", 30}},
			Run: func(a args) outputs {
				c := a.series("source")
				v := a.series("volume")
				p := a.int("period")
				out := talib.OBVZSCOREFn(c, v, p)
				return outputs{"": out}
			},
		},
		Def{
			ID: "PVI", Doc: "Positive Volume Index. Starts at 1000; updates only on bars where volume rises vs the previous bar.",
			Series: []string{"close", "volume"},
			Run: func(a args) outputs {
				c := a.series("close")
				v := a.series("volume")
				out := talib.PVIFn(c, v)
				return outputs{"": out}
			},
		},
		Def{
			ID: "PVR", Doc: "Price Volume Rank: 1 (close↑ vol↑), 2 (close↑ vol↓), 3 (close↓ vol↑), 4 (close↓ vol↓).",
			Series: []string{"close", "volume"},
			Run: func(a args) outputs {
				c := a.series("close")
				v := a.series("volume")
				out := talib.PVRFn(c, v)
				return outputs{"": out}
			},
		},
		Def{
			ID: "PVT", Doc: "Price Volume Trend (cumulative): pvt[i] = pvt[i-1] + volume[i] * (close[i] - close[i-1]) / close[i-1].",
			Series: []string{"close", "volume"},
			Run: func(a args) outputs {
				c := a.series("close")
				v := a.series("volume")
				out := talib.PVTFn(c, v)
				return outputs{"": out}
			},
		},
		Def{
			ID: "TMF", Doc: "Twiggs Money Flow: EMA(volume * money_flow_multiplier with prior-close trueHigh/Low) / EMA(volume).",
			Series: []string{"high", "low", "close", "volume"},
			Params: []Param{{"period", 21}},
			Run:    hlcvPeriod(talib.TMFFn),
		},
		Def{
			ID: "TVI", Doc: "Trade Volume Index: cumulative sign(Δclose vs ±min_tick) * volume.",
			Series: []string{"close", "volume"},
			Params: []Param{{"min_tick", 0.5}},
			Run: func(a args) outputs {
				c := a.series("close")
				v := a.series("volume")
				t := a.float("min_tick")
				out := talib.TVIFn(c, v, t)
				return outputs{"": out}
			},
		},
		Def{
			ID: "VO", Doc: "Volume Oscillator: 100 * (EMA(vol, fast) - EMA(vol, slow)) / EMA(vol, slow).",
			Series: []string{"volume"},
			Params: []Param{{"fast_period", 14}, {"slow_period", 28}},
			Run: func(a args) outputs {
				v := a.series("volume")
				out := talib.VOFn(v,
					a.int("fast_period"),
					a.int("slow_period"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "VOLRATIO", Doc: "Volume Ratio: volume[i] / SMA(volume, period). >1 means above-average volume.",
			Series: []string{"source"},
			Source: "volume",
			Params: []Param{{"period", 20}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				out := talib.VOLRATIOFn(v, p)
				return outputs{"": out}
			},
		},
		Def{
			ID: "VWAP", Doc: "Cumulative Volume Weighted Average Price using HLC3 typical price. It starts at the first bar, not at the start of each session.",
			Series: []string{"high", "low", "close", "volume"},
			Run:    hlcv(talib.VWAPFn),
		},
		Def{
			ID: "VWAPANCH", Doc: "Anchored VWAP that resets every `anchor_bars` bars (e.g. 390 for US equities daily session of 1m bars).",
			Series: []string{"high", "low", "close", "volume"},
			Params: []Param{{"anchor_bars", 390}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				v := a.series("volume")
				bars := a.int("anchor_bars")
				out := talib.VWAPANCHFn(h, l, c, v, bars)
				return outputs{"": out}
			},
		},
		Def{
			ID: "VWAPPCT", Doc: "Percentage deviation of close from the cumulative VWAP: 100 * (close - VWAP) / VWAP.",
			Series: []string{"high", "low", "close", "volume"},
			Run:    hlcv(talib.VWAPPCTFn),
		},
		Def{
			ID: "VWMA", Doc: "Volume Weighted Moving Average: SUM(real*volume, p) / SUM(volume, p).",
			Series: []string{"source", "volume"},
			Params: []Param{{"period", 20}},
			Run: func(a args) outputs {
				v := a.series("source")
				vol := a.series("volume")
				p := a.int("period")
				out := talib.VWMAFn(v, vol, p)
				return outputs{"": out}
			},
		},
		Def{
			ID: "WAD", Doc: "Williams Accumulation/Distribution: cumulative sum of price action vs the prior close's true high/low.",
			Series: []string{"high", "low", "close"},
			Run:    hlc(talib.WADFn),
		},
	)
}
