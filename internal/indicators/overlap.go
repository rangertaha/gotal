// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators

import "github.com/rangertaha/gotal/internal/talib"

func init() {
	add(OVERLAP,
		Def{
			ID: "ALLIGATOR", Doc: "Bill Williams Alligator: jaw=SMMA(13) lagged 8, teeth=SMMA(8) lagged 5, lips=SMMA(5) lagged 3 of (H+L)/2.",
			Series: []string{"high", "low"},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				j, t, lp := talib.ALLIGATORFn(h, l)
				return outputs{"jaw": j, "teeth": t, "lips": lp}
			},
		},
		Def{
			ID: "ALMA", Doc: "Arnaud Legoux Moving Average. Gaussian-weighted MA with `offset` (0..1) and `sigma` shape parameters.",
			Series: []string{"source"},
			Params: []Param{{"window", 9}, {"sigma", 6.0}, {"offset", 0.85}},
			Run: func(a args) outputs {
				v := a.series("source")
				w := a.int("window")
				sigma := a.float("sigma")
				off := a.float("offset")
				out := talib.ALMAFn(v, w, sigma, off)
				return outputs{"": out}
			},
		},
		Def{
			ID: "BBANDS", Doc: "Bollinger Bands. Returns upper, middle, lower.",
			Series: []string{"source"},
			Params: []Param{{"period", 5}, {"nbdevup", 2.0}, {"nbdevdn", 2.0}, {"matype", "SMA"}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				du := a.float("nbdevup")
				dd := a.float("nbdevdn")
				mt := a.ma("matype")
				u, m, l := talib.BBANDSFn(v, p, du, dd, mt)
				return outputs{"upper": u, "middle": m, "lower": l}
			},
		},
		Def{
			ID: "CAMARILLA", Doc: "Camarilla Pivot Points using prior bar's HLC. Returns pp, r1..r4, s1..s4.",
			Series: []string{"high", "low", "close"},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				pp, r1, r2, r3, r4, s1, s2, s3, s4 := talib.CAMARILLAFn(h, l, c)
				return outputs{
					"pp": pp, "r1": r1, "r2": r2, "r3": r3, "r4": r4,
					"s1": s1, "s2": s2, "s3": s3, "s4": s4,
				}
			},
		},
		Def{
			ID: "CHANDEXIT", Doc: "Chandelier Exit: ATR-offset trailing stops from rolling high (long) and rolling low (short).",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 22}, {"multiplier", 3.0}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p := a.int("period")
				m := a.float("multiplier")
				lo, sh := talib.CHANDELIEREXITFn(h, l, c, p, m)
				return outputs{"long_exit": lo, "short_exit": sh}
			},
		},
		Def{
			ID: "CKSP", Doc: "Chande Kroll Stop. Returns long_stop = highest(high - mult*ATR, max_period) and short_stop = lowest(low + mult*ATR, max_period).",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"atr_period", 10}, {"multiplier", 1.0}, {"max_period", 9}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				lo, sh := talib.CKSPFn(h, l, c,
					a.int("atr_period"),
					a.float("multiplier"),
					a.int("max_period"),
				)
				return outputs{"long_stop": lo, "short_stop": sh}
			},
		},
		Def{
			ID: "CPR", Doc: "Central Pivot Range using prior bar's HLC. Returns pivot, top central (tc), and bottom central (bc).",
			Series: []string{"high", "low", "close"},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p, tc, bc := talib.CPRFn(h, l, c)
				return outputs{"pivot": p, "tc": tc, "bc": bc}
			},
		},
		Def{
			ID: "DEMA", Doc: "Double Exponential Moving Average",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.DEMAFn),
		},
		Def{
			ID: "DEMARKPIV", Doc: "DeMark Pivot Points using prior bar's OHLC. Returns pp, r1, s1.",
			Series: []string{"open", "high", "low", "close"},
			Run: func(a args) outputs {
				o := a.series("open")
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				pp, r1, s1 := talib.DEMARKFn(o, h, l, c)
				return outputs{"pp": pp, "r1": r1, "s1": s1}
			},
		},
		Def{
			ID: "DONCHIAN", Doc: "Donchian Channels. Returns upper, middle, lower over the look-back period.",
			Series: []string{"high", "low"},
			Params: []Param{{"period", 20}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				p := a.int("period")
				u, m, lo := talib.DONCHIANFn(h, l, p)
				return outputs{"upper": u, "middle": m, "lower": lo}
			},
		},
		Def{
			ID: "EMA", Doc: "Exponential Moving Average",
			Series: []string{"source"},
			Params: []Param{{"period", 30}, {"alpha", 0.0}},
			Run:    ema,
		},
		Def{
			ID: "FCB", Doc: "Fractal Chaos Bands: most recent up-fractal high (upper) and down-fractal low (lower), carried forward.",
			Series: []string{"high", "low"},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				u, lo := talib.FCBFn(h, l)
				return outputs{"upper": u, "lower": lo}
			},
		},
		Def{
			ID: "FIBPIVOTS", Doc: "Fibonacci Pivot Points using prior bar's HLC. Returns pp, r1..r3, s1..s3.",
			Series: []string{"high", "low", "close"},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				pp, r1, r2, r3, s1, s2, s3 := talib.FIBPIVOTSFn(h, l, c)
				return outputs{
					"pp": pp, "r1": r1, "r2": r2, "r3": r3,
					"s1": s1, "s2": s2, "s3": s3,
				}
			},
		},
		Def{
			ID: "FRAMA", Doc: "Fractal Adaptive Moving Average (Ehlers): EMA whose smoothing constant adapts to the fractal dimension over an even `period`.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 16}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p := a.int("period")
				if p < 2 {
					p = 16
				}
				if p%2 != 0 {
					p--
				}
				out := talib.FRAMAFn(h, l, c, p)
				return outputs{"": out}
			},
		},
		Def{
			ID: "FWMA", Doc: "Fibonacci Weighted MA: weights are F_2..F_(p+1), newest weight largest.",
			Series: []string{"source"},
			Params: []Param{{"period", 10}},
			Run:    period(talib.FWMAFn),
		},
		Def{
			ID: "GAUSSIAN", Doc: "Ehlers 4-pole Gaussian Filter: sharper roll-off than EMA at the same nominal period.",
			Series: []string{"source"},
			Params: []Param{{"period", 20}},
			Run:    period(talib.GAUSSIANFn),
		},
		Def{
			ID: "GD", Doc: "Generalized DEMA: (1+v) * EMA(real, p) - v * EMA(EMA(real, p), p). v=0 is the EMA, v=1 is the DEMA.",
			Series: []string{"source"},
			Params: []Param{{"period", 10}, {"v", 0.7}},
			Run: func(a args) outputs {
				val := a.series("source")
				p := a.int("period")
				v := a.float("v")
				out := talib.GDFn(val, p, v)
				return outputs{"": out}
			},
		},
		Def{
			ID: "HILO", Doc: "Gann Hi-Lo activator. Returns hilo (selected MA based on trend) and direction (+1/-1).",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"high_length", 13}, {"low_length", 21}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				hl, dir := talib.HILOFn(h, l, c,
					a.int("high_length"),
					a.int("low_length"),
				)
				return outputs{"": hl, "direction": dir}
			},
		},
		Def{
			ID: "HMA", Doc: "Hull Moving Average (Alan Hull): WMA(2*WMA(p/2) - WMA(p), √p).",
			Series: []string{"source"},
			Params: []Param{{"period", 20}},
			Run:    period(talib.HMAFn),
		},
		Def{
			ID: "HT_TRENDLINE", Doc: "Hilbert Transform Instantaneous Trendline",
			Series: []string{"source"},
			Run:    real(talib.HTTRENDLINEFn),
		},
		Def{
			ID: "HWMA", Doc: "Holt-Winters MA: triple-exponential smoothing with level, trend, and acceleration constants.",
			Series: []string{"source"},
			Params: []Param{{"na", 0.2}, {"nb", 0.1}, {"nc", 0.1}},
			Run: func(a args) outputs {
				v := a.series("source")
				out := talib.HWMAFn(v,
					a.float("na"),
					a.float("nb"),
					a.float("nc"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "ICHIMOKU", Doc: "Ichimoku Cloud. Returns tenkan, kijun, senkou_a, senkou_b and chikou, each at the bar it is drawn at. The chikou is a later close, so it has no value for the newest bars or for live ticks.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"tenkan", 9}, {"kijun", 26}, {"senkou", 52}, {"displacement", 26}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				tk, kj, sa, sb, ch := talib.ICHIMOKUFn(h, l, c,
					a.int("tenkan"),
					a.int("kijun"),
					a.int("senkou"),
					a.int("displacement"),
				)
				return outputs{
					"tenkan":   tk,
					"kijun":    kj,
					"senkou_a": sa,
					"senkou_b": sb,
					"chikou":   ch,
				}
			},
		},
		Def{
			ID: "KAMA", Doc: "Kaufman Adaptive Moving Average",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.KAMAFn),
		},
		Def{
			ID: "MA", Doc: "Moving average of the type matype: SMA, EMA, WMA, DEMA, TEMA, TRIMA, KAMA or T3.",
			Series: []string{"source"},
			Params: []Param{{"period", 30}, {"matype", "SMA"}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				mt := a.ma("matype")
				out := talib.MA(v, p, mt)
				return outputs{"": out}
			},
		},
		Def{
			ID: "MAMA", Doc: "MESA Adaptive Moving Average. Returns mama, fama.",
			Series: []string{"source"},
			Params: []Param{{"fast_limit", 0.5}, {"slow_limit", 0.05}},
			Run: func(a args) outputs {
				v := a.series("source")
				fl := a.float("fast_limit")
				sl := a.float("slow_limit")
				m, f := talib.MAMAFn(v, fl, sl)
				return outputs{"": m, "fama": f}
			},
		},
		Def{
			ID: "MAVP", Doc: "Moving Average with Variable Period.",
			Series: []string{"source", "periods"},
			Params: []Param{{"min_period", 2}, {"max_period", 30}, {"matype", "SMA"}},
			Run: func(a args) outputs {
				v := a.series("source")
				periods := a.series("periods")
				mn := a.int("min_period")
				mx := a.int("max_period")
				mt := a.ma("matype")
				out := talib.MAVPFn(v, periods, mn, mx, mt)
				return outputs{"": out}
			},
		},
		Def{
			ID: "MCGINLEY", Doc: "McGinley Dynamic: MD[i] = MD[i-1] + (c - MD[i-1]) / (k * p * (c/MD[i-1])^4).",
			Series: []string{"source"},
			Params: []Param{{"period", 10}, {"k", 0.6}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				k := a.float("k")
				out := talib.MCGINLEYFn(v, p, k)
				return outputs{"": out}
			},
		},
		Def{
			ID: "MIDPOINT", Doc: "MidPoint over period: (max+min)/2",
			Series: []string{"source"},
			Params: []Param{{"period", 14}},
			Run:    period(talib.MIDPOINTFn),
		},
		Def{
			ID: "MIDPRICE", Doc: "MidPoint Price over period (high/low)",
			Series: []string{"high", "low"},
			Params: []Param{{"period", 14}},
			Run:    hlPeriod(talib.MIDPRICEFn),
		},
		Def{
			ID: "PWMA", Doc: "Pascal Weighted MA: weights are binomial coefficients C(p-1, k); central sample carries the heaviest weight.",
			Series: []string{"source"},
			Params: []Param{{"period", 10}},
			Run:    period(talib.PWMAFn),
		},
		Def{
			ID: "SAR", Doc: "Parabolic SAR.",
			Series: []string{"high", "low"},
			Params: []Param{{"acceleration", 0.02}, {"maximum", 0.2}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				acc := a.float("acceleration")
				mx := a.float("maximum")
				out := talib.SARFn(h, l, acc, mx)
				return outputs{"": out}
			},
		},
		Def{
			ID: "SAREXT", Doc: "Extended Parabolic SAR with separate long/short AF. Values are positive when short, TA-Lib returns them negative.",
			Series: []string{"high", "low"},
			Params: []Param{{"start_value", 0.0}, {"offset_on_reverse", 0.0}, {"acceleration_init_long", 0.02}, {"acceleration_long", 0.02}, {"acceleration_max_long", 0.2}, {"acceleration_init_short", 0.02}, {"acceleration_short", 0.02}, {"acceleration_max_short", 0.2}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				out := talib.SAREXTFn(h, l,
					a.float("start_value"),
					a.float("offset_on_reverse"),
					a.float("acceleration_init_long"),
					a.float("acceleration_long"),
					a.float("acceleration_max_long"),
					a.float("acceleration_init_short"),
					a.float("acceleration_short"),
					a.float("acceleration_max_short"))
				return outputs{"": out}
			},
		},
		Def{
			ID: "SINWMA", Doc: "Sine Weighted MA: weights w[k] = sin((k+1)·π / (p+1)), centred bell-shape.",
			Series: []string{"source"},
			Params: []Param{{"period", 14}},
			Run:    period(talib.SINWMAFn),
		},
		Def{
			ID: "SMA", Doc: "Simple Moving Average",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.SMAFn),
		},
		Def{
			ID: "SMMA", Doc: "Smoothed Moving Average (a.k.a. Wilder's RMA): (prev*(p-1)+curr)/p, seeded with the SMA of the first p bars.",
			Series: []string{"source"},
			Params: []Param{{"period", 14}},
			Run:    period(talib.SMMAFn),
		},
		Def{
			ID: "SSF", Doc: "Ehlers Super Smoother Filter (2-pole Butterworth). Sharper roll-off than EMA at the same period.",
			Series: []string{"source"},
			Params: []Param{{"period", 10}},
			Run:    period(talib.SSFFn),
		},
		Def{
			ID: "SUPERTREND", Doc: "SuperTrend, a stop that follows the trend at a multiple of the ATR. The direction is 1 when it is up and -1 when it is down.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 10}, {"multiplier", 3.0}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p := a.int("period")
				m := a.float("multiplier")
				tr, dir := talib.SUPERTRENDFn(h, l, c, p, m)
				return outputs{"": tr, "direction": dir}
			},
		},
		Def{
			ID: "SWMA", Doc: "Symmetric Weighted MA: classic 4-bar [1,2,2,1]/6 filter.",
			Series: []string{"source"},
			Run:    real(talib.SWMAFn),
		},
		Def{
			ID: "T3", Doc: "Tillson T3.",
			Series: []string{"source"},
			Params: []Param{{"period", 5}, {"v_factor", 0.7}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				vf := a.float("v_factor")
				out := talib.T3Fn(v, p, vf)
				return outputs{"": out}
			},
		},
		Def{
			ID: "TEMA", Doc: "Triple Exponential Moving Average",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.TEMAFn),
		},
		Def{
			ID: "TRIMA", Doc: "Triangular Moving Average",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.TRIMAFn),
		},
		Def{
			ID: "VIDYA", Doc: "Variable Index Dynamic Average: EMA whose smoothing is scaled by |CMO|/100 over `cmo_period`.",
			Series: []string{"source"},
			Params: []Param{{"period", 14}, {"cmo_period", 9}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				cp := a.int("cmo_period")
				out := talib.VIDYAFn(v, p, cp)
				return outputs{"": out}
			},
		},
		Def{
			ID: "VSTOP", Doc: "Volatility Stop: ATR-based trailing stop. Returns stop price and direction (+1/-1).",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 20}, {"multiplier", 2.0}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p := a.int("period")
				m := a.float("multiplier")
				s, dir := talib.VSTOPFn(h, l, c, p, m)
				return outputs{"": s, "direction": dir}
			},
		},
		Def{
			ID: "WMA", Doc: "Weighted Moving Average",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.WMAFn),
		},
		Def{
			ID: "WOODIE", Doc: "Woodie Pivot Points using prior bar's HLC. Returns pp, r1, r2, s1, s2.",
			Series: []string{"high", "low", "close"},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				pp, r1, r2, s1, s2 := talib.WOODIEFn(h, l, c)
				return outputs{"pp": pp, "r1": r1, "r2": r2, "s1": s1, "s2": s2}

			},
		},
		Def{
			ID: "ZLEMA", Doc: "Zero-Lag EMA (Ehlers): EMA of price pre-de-lagged by ⌊(p-1)/2⌋ samples.",
			Series: []string{"source"},
			Params: []Param{{"period", 20}},
			Run:    period(talib.ZLEMAFn),
		},
		Def{
			ID: "ZLHMA", Doc: "Zero-Lag Hull MA: HMA computed on a de-lagged source (src[i] = 2*real[i] - real[i-(p-1)/2]).",
			Series: []string{"source"},
			Params: []Param{{"period", 20}},
			Run:    period(talib.ZLHMAFn),
		},
	)
}
