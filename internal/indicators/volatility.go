// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators

import "github.com/rangertaha/gotal/internal/talib"

func init() {
	add(VOLATILITY,
		Def{
			ID: "ABERRATION", Doc: "Aberration: ATR bands around SMA(HLC3). Returns upper, middle, lower.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"length", 5}, {"atr_length", 15}, {"atr_mult", 1.0}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				u, m, lo := talib.ABERRATIONFn(h, l, c,
					a.int("length"),
					a.int("atr_length"),
					a.float("atr_mult"),
				)
				return outputs{"upper": u, "middle": m, "lower": lo}
			},
		},
		Def{
			ID: "ACCBANDS", Doc: "Acceleration Bands. Returns upper, middle, lower SMA over `period` bars.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 20}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p := a.int("period")
				u, m, lo := talib.ACCBANDSFn(h, l, c, p)
				return outputs{"upper": u, "middle": m, "lower": lo}
			},
		},
		Def{
			ID: "ATR", Doc: "Average True Range",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.ATRFn),
		},
		Def{
			ID: "ATRBANDS", Doc: "ATR Bands: SMA(close, p) ± mult * ATR(h,l,c, p). Returns upper, middle, lower.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}, {"multiplier", 2.0}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p := a.int("period")
				m := a.float("multiplier")
				u, mid, lo := talib.ATRBANDSFn(h, l, c, p, m)
				return outputs{"upper": u, "middle": mid, "lower": lo}
			},
		},
		Def{
			ID: "BBSQUEEZE", Doc: "Boolean (1/0): 1 when the current Bollinger Bandwidth is at the lowest in the last `lookback` bars.",
			Series: []string{"source"},
			Params: []Param{{"period", 20}, {"dev", 2.0}, {"lookback", 120}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				lb := a.int("lookback")
				d := a.float("dev")
				out := talib.BBSQUEEZEFn(v, p, d, lb)
				return outputs{"": out}
			},
		},
		Def{
			ID: "BBW", Doc: "Bollinger Bandwidth (%): 100 * (upper - lower) / middle.",
			Series: []string{"source"},
			Params: []Param{{"period", 20}, {"nbdevup", 2.0}, {"nbdevdn", 2.0}},
			Run: func(a args) outputs {
				v := a.series("source")
				out := talib.BBWFn(v,
					a.int("period"),
					a.float("nbdevup"),
					a.float("nbdevdn"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "CHAIKINVOL", Doc: "Chaikin Volatility: 100 * ROC(EMA(H-L, ema_period), roc_period).",
			Series: []string{"high", "low"},
			Params: []Param{{"ema_period", 10}, {"roc_period", 10}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				out := talib.CHAIKINVOLFn(h, l,
					a.int("ema_period"),
					a.int("roc_period"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "CHOP", Doc: "Choppiness Index: 100 * log10(SUM(TR,p) / (HHV(high,p) - LLV(low,p))) / log10(p).",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.CHOPFn),
		},
		Def{
			ID: "EMAENV", Doc: "EMA-based Envelope: EMA(close, p) * (1 ± pct/100). Returns upper, middle, lower.",
			Series: []string{"source"},
			Params: []Param{{"period", 20}, {"percent", 2.5}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				pct := a.float("percent")
				u, m, lo := talib.EMAENVFn(v, p, pct)
				return outputs{"upper": u, "middle": m, "lower": lo}
			},
		},
		Def{
			ID: "ENVELOPE", Doc: "Moving Average Envelope: SMA(close, p) * (1 ± pct/100). Returns upper, middle, lower.",
			Series: []string{"source"},
			Params: []Param{{"period", 20}, {"percent", 2.5}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				pct := a.float("percent")
				u, m, lo := talib.ENVELOPEFn(v, p, pct)
				return outputs{"upper": u, "middle": m, "lower": lo}
			},
		},
		Def{
			ID: "GARCH", Doc: "GARCH(1,1) volatility: fits omega, alpha and beta to the log returns, and returns the conditional standard deviation and variance of each bar. The fit uses the whole series, so early bars depend on later ones.",
			Series: []string{"source"},
			Params: []Param{{"max_iter", 200}},
			Run: func(a args) outputs {
				v := a.series("source")
				return garch(v, a.int("max_iter"))
			},
		},
		Def{
			ID: "HWC", Doc: "Holt-Winters Channel: HWMA mid ± scalar * STDDEV(close - HWMA, channel_period). Returns upper, middle, lower.",
			Series: []string{"source"},
			Params: []Param{{"na", 0.2}, {"nb", 0.1}, {"nc", 0.1}, {"channel_period", 20}, {"scalar", 1.0}},
			Run: func(a args) outputs {
				v := a.series("source")
				u, m, lo := talib.HWCFn(v,
					a.float("na"),
					a.float("nb"),
					a.float("nc"),
					a.int("channel_period"),
					a.float("scalar"),
				)
				return outputs{"upper": u, "middle": m, "lower": lo}
			},
		},
		Def{
			ID: "KC", Doc: "Keltner Channels: EMA(close, p) ± mult * ATR(h,l,c, p). Returns upper, middle, lower.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 20}, {"multiplier", 2.0}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p := a.int("period")
				m := a.float("multiplier")
				u, mid, lo := talib.KCFn(h, l, c, p, m)
				return outputs{"upper": u, "middle": mid, "lower": lo}
			},
		},
		Def{
			ID: "MASSI", Doc: "Mass Index: rolling sum of EMA9(H-L)/EMA9(EMA9(H-L)) over `period` bars.",
			Series: []string{"high", "low"},
			Params: []Param{{"period", 25}},
			Run:    hlPeriod(talib.MASSIFn),
		},
		Def{
			ID: "NATR", Doc: "Normalized Average True Range",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.NATRFn),
		},
		Def{
			ID: "PDIST", Doc: "Price Distance: 2*(high - low) - |close - open| + |open - close[-1]|.",
			Series: []string{"open", "high", "low", "close"},
			Run:    ohlc(talib.PDISTFn),
		},
		Def{
			ID: "RANGEPCT", Doc: "Bar range as a percentage of close: 100 * (high - low) / close.",
			Series: []string{"high", "low", "close"},
			Run:    hlc(talib.RANGEPCTFn),
		},
		Def{
			ID: "RATRPCT", Doc: "TR / ATR(h,l,c, period). >1 means today's true range is larger than the recent average.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.RANGEATRPCTFn),
		},
		Def{
			ID: "THERMO", Doc: "Elder Thermometer: max(|Δhigh|, |Δlow|) and its EMA-smoothed value.",
			Series: []string{"high", "low"},
			Params: []Param{{"period", 20}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				p := a.int("period")
				t, sm := talib.THERMOFn(h, l, p)
				return outputs{"": t, "smoothed": sm}
			},
		},
		Def{
			ID: "TRANGE", Doc: "True Range",
			Series: []string{"high", "low", "close"},
			Run:    hlc(talib.TRANGEFn),
		},
		Def{
			ID: "TRANGESMOOTH", Doc: "EMA-smoothed True Range over `period` bars.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.TRANGESMOOTHFn),
		},
		Def{
			ID: "TRPCT", Doc: "True Range as a percentage of close: 100 * TR / close.",
			Series: []string{"high", "low", "close"},
			Run:    hlc(talib.TRUERANGEPCTFn),
		},
		Def{
			ID: "ULCER", Doc: "Ulcer Index: sqrt(SUM(drawdown^2, p) / p) where drawdown = 100*(close - max(close,p))/max(close,p).",
			Series: []string{"source"},
			Params: []Param{{"period", 14}},
			Run:    period(talib.UIFn),
		},
		Def{
			ID: "WMAENV", Doc: "WMA-based envelope: WMA(close, p) * (1 ± pct/100). Returns upper, middle, lower.",
			Series: []string{"source"},
			Params: []Param{{"period", 20}, {"percent", 2.5}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				pct := a.float("percent")
				u, m, lo := talib.WMAENVFn(v, p, pct)
				return outputs{"upper": u, "middle": m, "lower": lo}
			},
		},
	)
}
