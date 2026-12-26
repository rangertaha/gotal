// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators

import "github.com/rangertaha/gotal/internal/talib"

func init() {
	add(MOMENTUM,
		Def{
			ID: "ADX", Doc: "Average Directional Movement Index",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.ADXFn),
		},
		Def{
			ID: "ADXR", Doc: "Average Directional Movement Index Rating",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.ADXRFn),
		},
		Def{
			ID: "AO", Doc: "Awesome Oscillator: SMA((H+L)/2, 5) − SMA((H+L)/2, 34).",
			Series: []string{"high", "low"},
			Run:    hl(talib.AOFn),
		},
		Def{
			ID: "AOACC", Doc: "Bill Williams' Acceleration/Deceleration: AO - SMA(AO, 5).",
			Series: []string{"high", "low"},
			Run:    hl(talib.AOACCFn),
		},
		Def{
			ID: "APO", Doc: "Absolute Price Oscillator",
			Series: []string{"source"},
			Params: []Param{{"fast_period", 12}, {"slow_period", 26}, {"matype", "SMA"}},
			Run: func(a args) outputs {
				v := a.series("source")
				fp := a.int("fast_period")
				sp := a.int("slow_period")
				mt := a.ma("matype")
				out := talib.APOFn(v, fp, sp, mt)
				return outputs{"": out}
			},
		},
		Def{
			ID: "AROON", Doc: "Aroon up/down. Returns down, up.",
			Series: []string{"high", "low"},
			Params: []Param{{"period", 14}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				p := a.int("period")
				d, u := talib.AROONFn(h, l, p)
				return outputs{"down": d, "up": u}
			},
		},
		Def{
			ID: "AROONOSC", Doc: "Aroon Oscillator",
			Series: []string{"high", "low"},
			Params: []Param{{"period", 14}},
			Run:    hlPeriod(talib.AROONOSCFn),
		},
		Def{
			ID: "BBP", Doc: "Bollinger %B: (close - lower) / (upper - lower).",
			Series: []string{"source"},
			Params: []Param{{"period", 20}, {"nbdevup", 2.0}, {"nbdevdn", 2.0}},
			Run: func(a args) outputs {
				v := a.series("source")
				out := talib.BBPFn(v,
					a.int("period"),
					a.float("nbdevup"),
					a.float("nbdevdn"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "BBPSIGNAL", Doc: "Bollinger %B with an EMA-smoothed signal line.",
			Series: []string{"source"},
			Params: []Param{{"period", 20}, {"nbdevup", 2.0}, {"nbdevdn", 2.0}, {"signal_period", 9}},
			Run: func(a args) outputs {
				v := a.series("source")
				b, sig := talib.BBPSIGNALFn(v,
					a.int("period"),
					a.float("nbdevup"),
					a.float("nbdevdn"),
					a.int("signal_period"),
				)
				return outputs{"bbp": b, "signal": sig}
			},
		},
		Def{
			ID: "BIAS", Doc: "Bias: 100 * (close - SMA(close, p)) / SMA(close, p).",
			Series: []string{"source"},
			Params: []Param{{"period", 26}},
			Run:    period(talib.BIASFn),
		},
		Def{
			ID: "BOP", Doc: "Balance of Power",
			Series: []string{"open", "high", "low", "close"},
			Run:    ohlc(talib.BOPFn),
		},
		Def{
			ID: "BRAR", Doc: "BRAR. Returns AR (open vs range) and BR (prior close vs range) over `period` bars.",
			Series: []string{"open", "high", "low", "close"},
			Params: []Param{{"period", 26}},
			Run: func(a args) outputs {
				o := a.series("open")
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p := a.int("period")
				ar, br := talib.BRARFn(o, h, l, c, p)
				return outputs{"ar": ar, "br": br}
			},
		},
		Def{
			ID: "CCI", Doc: "Commodity Channel Index",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.CCIFn),
		},
		Def{
			ID: "CFO", Doc: "Chande Forecast Oscillator: 100 * (real - TSF(real, p)) / real.",
			Series: []string{"source"},
			Params: []Param{{"period", 9}},
			Run:    period(talib.CFOFn),
		},
		Def{
			ID: "CMO", Doc: "Chande Momentum Oscillator",
			Series: []string{"source"},
			Params: []Param{{"period", 14}},
			Run:    period(talib.CMOFn),
		},
		Def{
			ID: "COPPOCK", Doc: "Coppock Curve: WMA(ROC(c, long) + ROC(c, short), wma_period). Defaults 14/11/10.",
			Series: []string{"source"},
			Params: []Param{{"long_period", 14}, {"short_period", 11}, {"wma_period", 10}},
			Run: func(a args) outputs {
				v := a.series("source")
				out := talib.COPPOCKFn(v,
					a.int("long_period"),
					a.int("short_period"),
					a.int("wma_period"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "CRSI", Doc: "Connors RSI = (RSI(close, rsi_period) + RSI(streak, streak_period) + percent_rank(ROC, rank_period)) / 3.",
			Series: []string{"source"},
			Params: []Param{{"rsi_period", 3}, {"streak_period", 2}, {"rank_period", 100}},
			Run: func(a args) outputs {
				v := a.series("source")
				out := talib.CRSIFn(v,
					a.int("rsi_period"),
					a.int("streak_period"),
					a.int("rank_period"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "CTI", Doc: "Correlation Trend Indicator: rolling Pearson correlation of price vs a linear time index over p bars.",
			Series: []string{"source"},
			Params: []Param{{"period", 12}},
			Run:    period(talib.CTIFn),
		},
		Def{
			ID: "DEM", Doc: "DeMarker: SMA(demax, p) / (SMA(demax, p) + SMA(demin, p)) where demax = max(Δhigh, 0), demin = max(-Δlow, 0).",
			Series: []string{"high", "low"},
			Params: []Param{{"period", 14}},
			Run:    hlPeriod(talib.DEMFn),
		},
		Def{
			ID: "DONCHIANPCT", Doc: "Donchian %B: (close - lower) / (upper - lower) over `period` bars.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 20}},
			Run:    hlcPeriod(talib.DONCHIANPCTFn),
		},
		Def{
			ID: "DPO", Doc: "Detrended Price Oscillator: close[i - (p/2+1)] - SMA(close, p)[i].",
			Series: []string{"source"},
			Params: []Param{{"period", 20}},
			Run:    period(talib.DPOFn),
		},
		Def{
			ID: "DX", Doc: "Directional Movement Index",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.DXFn),
		},
		Def{
			ID: "EMADIFF", Doc: "EMA(real, fast) - EMA(real, slow). The MACD line absent the signal smoothing.",
			Series: []string{"source"},
			Params: []Param{{"fast_period", 12}, {"slow_period", 26}},
			Run: func(a args) outputs {
				v := a.series("source")
				out := talib.EMADIFFFn(v,
					a.int("fast_period"),
					a.int("slow_period"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "ER", Doc: "Kaufman Efficiency Ratio: |close - close[-p]| / SUM(|Δclose|, p). Range [0,1].",
			Series: []string{"source"},
			Params: []Param{{"period", 10}},
			Run:    period(talib.ERFn),
		},
		Def{
			ID: "ERI", Doc: "Elder Ray Index. Returns bull = high - EMA(close,p) and bear = low - EMA(close,p).",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 13}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p := a.int("period")
				bull, bear := talib.ERIFn(h, l, c, p)
				return outputs{"bull": bull, "bear": bear}
			},
		},
		Def{
			ID: "FISHER", Doc: "Ehlers Fisher Transform of (H+L)/2. Returns fisher and a one-bar lagged signal series.",
			Series: []string{"high", "low"},
			Params: []Param{{"period", 9}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				p := a.int("period")
				f, sig := talib.FISHERFn(h, l, p)
				return outputs{"": f, "signal": sig}
			},
		},
		Def{
			ID: "GATOR", Doc: "Gator Oscillator (Bill Williams): upper = |jaw - teeth|, lower = -|teeth - lips|.",
			Series: []string{"high", "low"},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				u, lo := talib.GATORFn(h, l)
				return outputs{"upper": u, "lower": lo}
			},
		},
		Def{
			ID: "IFISHER", Doc: "Inverse Fisher Transform of a signal. Returns tanh(amplitude * source), from -1 to 1. It is often run on (RSI-50)*0.1.",
			Series: []string{"source"},
			Params: []Param{{"amplitude", 1.0}},
			Run: func(a args) outputs {
				v := a.series("source")
				amp := a.float("amplitude")
				out := talib.IFISHERFn(v, amp)
				return outputs{"": out}
			},
		},
		Def{
			ID: "INERTIA", Doc: "Inertia: linear regression smoothing of RVI over `regression_period`.",
			Series: []string{"open", "high", "low", "close"},
			Params: []Param{{"rvi_period", 14}, {"regression_period", 20}},
			Run: func(a args) outputs {
				o := a.series("open")
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				rp := a.int("rvi_period")
				gp := a.int("regression_period")
				out := talib.INERTIAFn(o, h, l, c, rp, gp)
				return outputs{"": out}
			},
		},
		Def{
			ID: "KCB", Doc: "Keltner %B: (close - lower_kc) / (upper_kc - lower_kc).",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 20}, {"multiplier", 2.0}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p := a.int("period")
				m := a.float("multiplier")
				out := talib.KCBFn(h, l, c, p, m)
				return outputs{"": out}
			},
		},
		Def{
			ID: "KDJ", Doc: "KDJ stochastic. Returns k, d, j series. K and D are 2/3-1/3 smoothings of the raw stochastic; J = 3K - 2D.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 9}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p := a.int("period")
				k, d, j := talib.KDJFn(h, l, c, p)
				return outputs{"k": k, "d": d, "j": j}
			},
		},
		Def{
			ID: "KST", Doc: "Know Sure Thing: weighted sum of four ROC SMAs plus an SMA-smoothed signal.",
			Series: []string{"source"},
			Params: []Param{{"roc1", 10}, {"roc2", 15}, {"roc3", 20}, {"roc4", 30}, {"sma1", 10}, {"sma2", 10}, {"sma3", 10}, {"sma4", 15}, {"signal_period", 9}},
			Run: func(a args) outputs {
				v := a.series("source")
				k, sig := talib.KSTFn(v,
					a.int("roc1"), a.int("roc2"),
					a.int("roc3"), a.int("roc4"),
					a.int("sma1"), a.int("sma2"),
					a.int("sma3"), a.int("sma4"),
					a.int("signal_period"),
				)
				return outputs{"": k, "signal": sig}
			},
		},
		Def{
			ID: "MACD", Doc: "MACD. Returns macd, signal, histogram.",
			Series: []string{"source"},
			Params: []Param{{"fast_period", 12}, {"slow_period", 26}, {"signal_period", 9}},
			Run: func(a args) outputs {
				v := a.series("source")
				fp := a.int("fast_period")
				sp := a.int("slow_period")
				gp := a.int("signal_period")
				m, sg, h := talib.MACDFn(v, fp, sp, gp)
				return outputs{"": m, "signal": sg, "hist": h}
			},
		},
		Def{
			ID: "MACDEXT", Doc: "MACDEXT with controllable MA kinds.",
			Series: []string{"source"},
			Params: []Param{{"fast_period", 12}, {"fast_matype", "SMA"}, {"slow_period", 26}, {"slow_matype", "SMA"}, {"signal_period", 9}, {"signal_matype", "SMA"}},
			Run: func(a args) outputs {
				v := a.series("source")
				fp := a.int("fast_period")
				fma := a.ma("fast_matype")
				sp := a.int("slow_period")
				sma := a.ma("slow_matype")
				gp := a.int("signal_period")
				gma := a.ma("signal_matype")
				m, sg, h := talib.MACDEXTFn(v, fp, fma, sp, sma, gp, gma)
				return outputs{"": m, "signal": sg, "hist": h}
			},
		},
		Def{
			ID: "MACDFIX", Doc: "MACDFIX (fast=12, slow=26 fixed).",
			Series: []string{"source"},
			Params: []Param{{"signal_period", 9}},
			Run: func(a args) outputs {
				v := a.series("source")
				gp := a.int("signal_period")
				m, sg, h := talib.MACDFIXFn(v, gp)
				return outputs{"": m, "signal": sg, "hist": h}
			},
		},
		Def{
			ID: "MACDHIST", Doc: "Only the histogram of the MACD (macd - signal).",
			Series: []string{"source"},
			Params: []Param{{"fast_period", 12}, {"slow_period", 26}, {"signal_period", 9}},
			Run: func(a args) outputs {
				v := a.series("source")
				out := talib.MACDHISTFn(v,
					a.int("fast_period"),
					a.int("slow_period"),
					a.int("signal_period"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "MACDPCT", Doc: "MACD divided by close in percent: 100 * MACD / close.",
			Series: []string{"source"},
			Params: []Param{{"fast_period", 12}, {"slow_period", 26}, {"signal_period", 9}},
			Run: func(a args) outputs {
				v := a.series("source")
				out := talib.MACDPCTFn(v,
					a.int("fast_period"),
					a.int("slow_period"),
					a.int("signal_period"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "MACDV", Doc: "MACD-V: (EMA(close, fast) - EMA(close, slow)) / ATR(slow) * 100. Returns macd_v, signal, histogram.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"fast_period", 12}, {"slow_period", 26}, {"signal_period", 9}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				m, s, hi := talib.MACDVFn(h, l, c,
					a.int("fast_period"),
					a.int("slow_period"),
					a.int("signal_period"),
				)
				return outputs{"": m, "signal": s, "hist": hi}
			},
		},
		Def{
			ID: "MACDZL", Doc: "Zero-Lag MACD: ZLEMA(fast) - ZLEMA(slow), with ZLEMA signal and histogram.",
			Series: []string{"source"},
			Params: []Param{{"fast_period", 12}, {"slow_period", 26}, {"signal_period", 9}},
			Run: func(a args) outputs {
				v := a.series("source")
				m, s, h := talib.MACDZLFn(v,
					a.int("fast_period"),
					a.int("slow_period"),
					a.int("signal_period"),
				)
				return outputs{"": m, "signal": s, "hist": h}
			},
		},
		Def{
			ID: "MACDZLHIST", Doc: "Zero-Lag MACD histogram only (zl_macd - zl_signal).",
			Series: []string{"source"},
			Params: []Param{{"fast_period", 12}, {"slow_period", 26}, {"signal_period", 9}},
			Run: func(a args) outputs {
				v := a.series("source")
				out := talib.MACDZLHISTFn(v,
					a.int("fast_period"),
					a.int("slow_period"),
					a.int("signal_period"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "MANSFIELD", Doc: "Mansfield Relative Strength: 100 * (a/b - SMA(a/b, p)) / SMA(a/b, p). Compares asset `a` to benchmark `b`.",
			Series: []string{"source1", "source2"},
			Params: []Param{{"period", 52}},
			Run:    twoPeriod(talib.MANSFIELDFn),
		},
		Def{
			ID: "MFI", Doc: "Money Flow Index",
			Series: []string{"high", "low", "close", "volume"},
			Params: []Param{{"period", 14}},
			Run:    hlcvPeriod(talib.MFIFn),
		},
		Def{
			ID: "MINUS_DI", Doc: "Minus Directional Indicator",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.MINUSDIFn),
		},
		Def{
			ID: "MINUS_DM", Doc: "Minus Directional Movement",
			Series: []string{"high", "low"},
			Params: []Param{{"period", 14}},
			Run:    hlPeriod(talib.MINUSDMFn),
		},
		Def{
			ID: "MOM", Doc: "Momentum",
			Series: []string{"source"},
			Params: []Param{{"period", 10}},
			Run:    period(talib.MOMFn),
		},
		Def{
			ID: "PGO", Doc: "Pretty Good Oscillator: (close - SMA(close,p)) / EMA(TR, p).",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.PGOFn),
		},
		Def{
			ID: "PLUS_DI", Doc: "Plus Directional Indicator",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.PLUSDIFn),
		},
		Def{
			ID: "PLUS_DM", Doc: "Plus Directional Movement",
			Series: []string{"high", "low"},
			Params: []Param{{"period", 14}},
			Run:    hlPeriod(talib.PLUSDMFn),
		},
		Def{
			ID: "PPO", Doc: "Percentage Price Oscillator",
			Series: []string{"source"},
			Params: []Param{{"fast_period", 12}, {"slow_period", 26}, {"matype", "SMA"}},
			Run: func(a args) outputs {
				v := a.series("source")
				fp := a.int("fast_period")
				sp := a.int("slow_period")
				mt := a.ma("matype")
				out := talib.PPOFn(v, fp, sp, mt)
				return outputs{"": out}
			},
		},
		Def{
			ID: "PSL", Doc: "Psychological Line: 100 * (count of up bars over the last p bars) / p.",
			Series: []string{"source"},
			Params: []Param{{"period", 12}},
			Run:    period(talib.PSLFn),
		},
		Def{
			ID: "PWO", Doc: "Percent Williams Oscillator: 100 * (WMA(real, fast) - WMA(real, slow)) / WMA(real, slow).",
			Series: []string{"source"},
			Params: []Param{{"fast_period", 13}, {"slow_period", 34}},
			Run: func(a args) outputs {
				v := a.series("source")
				out := talib.PWOFn(v,
					a.int("fast_period"),
					a.int("slow_period"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "QQE", Doc: "Quantitative Qualitative Estimation (simplified). Returns rsi_ma (EMA of RSI) and dar (dynamic ATR-of-RSI band).",
			Series: []string{"source"},
			Params: []Param{{"period", 14}, {"smooth", 5}, {"factor", 4.236}},
			Run: func(a args) outputs {
				v := a.series("source")
				rm, dar := talib.QQEFn(v,
					a.int("period"),
					a.int("smooth"),
					a.float("factor"),
				)
				return outputs{"": rm, "dar": dar}
			},
		},
		Def{
			ID: "REFLEX", Doc: "Ehlers Reflex: SSF-prefiltered mean-reversion oscillator.",
			Series: []string{"source"},
			Params: []Param{{"period", 20}},
			Run:    period(talib.REFLEXFn),
		},
		Def{
			ID: "RMI", Doc: "Relative Momentum Index: RSI variant comparing close to close[t-momentum] with Wilder smoothing.",
			Series: []string{"source"},
			Params: []Param{{"period", 14}, {"momentum", 4}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				m := a.int("momentum")
				out := talib.RMIFn(v, p, m)
				return outputs{"": out}
			},
		},
		Def{
			ID: "ROC", Doc: "Rate of change",
			Series: []string{"source"},
			Params: []Param{{"period", 10}},
			Run:    period(talib.ROCFn),
		},
		Def{
			ID: "ROCP", Doc: "Rate of change Percentage",
			Series: []string{"source"},
			Params: []Param{{"period", 10}},
			Run:    period(talib.ROCPFn),
		},
		Def{
			ID: "ROCR", Doc: "Rate of change Ratio",
			Series: []string{"source"},
			Params: []Param{{"period", 10}},
			Run:    period(talib.ROCRFn),
		},
		Def{
			ID: "ROCR100", Doc: "Rate of change Ratio (×100)",
			Series: []string{"source"},
			Params: []Param{{"period", 10}},
			Run:    period(talib.ROCR100Fn),
		},
		Def{
			ID: "ROCS", Doc: "Smoothed ROC: SMA(ROC(real, period), smooth).",
			Series: []string{"source"},
			Params: []Param{{"period", 10}, {"smooth", 10}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				s := a.int("smooth")
				out := talib.ROCSFn(v, p, s)
				return outputs{"": out}
			},
		},
		Def{
			ID: "RSI", Doc: "Relative Strength Index",
			Series: []string{"source"},
			Params: []Param{{"period", 14}},
			Run:    period(talib.RSIFn),
		},
		Def{
			ID: "RSISMOOTH", Doc: "EMA-smoothed RSI: EMA(RSI(close, rsi_period), smooth_period).",
			Series: []string{"source"},
			Params: []Param{{"rsi_period", 14}, {"smooth_period", 5}},
			Run: func(a args) outputs {
				v := a.series("source")
				rp := a.int("rsi_period")
				sp := a.int("smooth_period")
				out := talib.RSISMOOTHFn(v, rp, sp)
				return outputs{"": out}
			},
		},
		Def{
			ID: "RVI", Doc: "Relative Vigor Index. Returns rvi and a 4-bar SWMA signal.",
			Series: []string{"open", "high", "low", "close"},
			Params: []Param{{"period", 10}},
			Run: func(a args) outputs {
				o := a.series("open")
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p := a.int("period")
				r, sig := talib.RVIFn(o, h, l, c, p)
				return outputs{"": r, "signal": sig}
			},
		},
		Def{
			ID: "SMI", Doc: "Stochastic Momentum Index. Returns smi and an EMA-smoothed signal.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"length", 10}, {"smooth_period", 3}, {"signal_period", 3}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				s, sig := talib.SMIFn(h, l, c,
					a.int("length"),
					a.int("smooth_period"),
					a.int("signal_period"),
				)
				return outputs{"": s, "signal": sig}
			},
		},
		Def{
			ID: "SQUEEZE", Doc: "LazyBear Squeeze Momentum. Returns squeeze (1 when Bollinger inside Keltner) and momentum (LINEARREG of detrended price).",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"bb_length", 20}, {"bb_mult", 2.0}, {"kc_length", 20}, {"kc_mult", 1.5}, {"mom_length", 12}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				sq, mom := talib.SQUEEZEFn(h, l, c,
					a.int("bb_length"),
					a.float("bb_mult"),
					a.int("kc_length"),
					a.float("kc_mult"),
					a.int("mom_length"),
				)
				return outputs{"": sq, "momentum": mom}
			},
		},
		Def{
			ID: "SQUEEZEPRO", Doc: "TTM Squeeze Pro. Tracks Bollinger-inside-Keltner compression at 3 KC widths plus the LINEARREG momentum series.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"bb_length", 20}, {"bb_mult", 2.0}, {"kc_length", 20}, {"kc_mult_low", 2.0}, {"kc_mult_mid", 1.5}, {"kc_mult_high", 1.0}, {"mom_length", 12}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				sLow, sMid, sHigh, mom := talib.SQUEEZEPROFn(h, l, c,
					a.int("bb_length"),
					a.float("bb_mult"),
					a.int("kc_length"),
					a.float("kc_mult_low"),
					a.float("kc_mult_mid"),
					a.float("kc_mult_high"),
					a.int("mom_length"),
				)
				return outputs{
					"squeeze_low":  sLow,
					"squeeze_mid":  sMid,
					"squeeze_high": sHigh,
					"momentum":     mom,
				}
			},
		},
		Def{
			ID: "STC", Doc: "Schaff Trend Cycle: double-stochastic of MACD. Defaults fast=23, slow=50, cycle=10, factor=0.5.",
			Series: []string{"source"},
			Params: []Param{{"fast_period", 23}, {"slow_period", 50}, {"cycle", 10}, {"factor", 0.5}},
			Run: func(a args) outputs {
				v := a.series("source")
				out := talib.STCFn(v,
					a.int("fast_period"),
					a.int("slow_period"),
					a.int("cycle"),
					a.float("factor"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "STOCH", Doc: "Stochastic Oscillator (slow). Returns k, d.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"fast_k_period", 5}, {"slow_k_period", 3}, {"slow_k_matype", "SMA"}, {"slow_d_period", 3}, {"slow_d_matype", "SMA"}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				fk := a.int("fast_k_period")
				sk := a.int("slow_k_period")
				skma := a.ma("slow_k_matype")
				sd := a.int("slow_d_period")
				sdma := a.ma("slow_d_matype")
				k, d := talib.STOCHFn(h, l, c, fk, sk, skma, sd, sdma)
				return outputs{"k": k, "d": d}
			},
		},
		Def{
			ID: "STOCHDIFF", Doc: "Stochastic spread: slow K - slow D (SMA-smoothed) over the configured periods.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"fast_k_period", 14}, {"slow_k_period", 3}, {"slow_d_period", 3}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				out := talib.STOCHDIFFFn(h, l, c,
					a.int("fast_k_period"),
					a.int("slow_k_period"),
					a.int("slow_d_period"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "STOCHF", Doc: "Stochastic Fast. Returns k, d.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"fast_k_period", 5}, {"fast_d_period", 3}, {"fast_d_matype", "SMA"}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				fk := a.int("fast_k_period")
				fd := a.int("fast_d_period")
				fdma := a.ma("fast_d_matype")
				k, d := talib.STOCHFFn(h, l, c, fk, fd, fdma)
				return outputs{"k": k, "d": d}
			},
		},
		Def{
			ID: "STOCHRSI", Doc: "Stochastic RSI",
			Series: []string{"source"},
			Params: []Param{{"period", 14}, {"fast_k_period", 5}, {"fast_d_period", 3}, {"fast_d_matype", "SMA"}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				fk := a.int("fast_k_period")
				fd := a.int("fast_d_period")
				fdma := a.ma("fast_d_matype")
				k, d := talib.STOCHRSIFn(v, p, fk, fd, fdma)
				return outputs{"k": k, "d": d}
			},
		},
		Def{
			ID: "SWINGINDEX", Doc: "Wilder Swing Index (simplified, no limit-move scaling): 50 * Δclose-style numerator / max(|h - c[-1]|, |l - c[-1]|).",
			Series: []string{"open", "high", "low", "close"},
			Run:    ohlc(talib.SWINGINDEXFn),
		},
		Def{
			ID: "TDI", Doc: "Trader's Dynamic Index. Returns rsi (raw), mab, mbl, upper, middle, lower bands of RSI.",
			Series: []string{"source"},
			Params: []Param{{"rsi_period", 13}, {"mab_period", 2}, {"mbl_period", 7}, {"band_period", 34}, {"dev_mult", 1.6185}},
			Run: func(a args) outputs {
				v := a.series("source")
				rsi, mab, mbl, u, m, lo := talib.TDIFn(v,
					a.int("rsi_period"),
					a.int("mab_period"),
					a.int("mbl_period"),
					a.int("band_period"),
					a.float("dev_mult"),
				)
				return outputs{
					"rsi": rsi, "mab": mab, "mbl": mbl,
					"upper": u, "middle": m, "lower": lo,
				}
			},
		},
		Def{
			ID: "TII", Doc: "Trend Intensity Index: 100 * SUM(positive deviations) / (SUM(positive) + SUM(negative)) over (sma_period, sum_period).",
			Series: []string{"source"},
			Params: []Param{{"sma_period", 60}, {"sum_period", 30}},
			Run: func(a args) outputs {
				v := a.series("source")
				out := talib.TIIFn(v,
					a.int("sma_period"),
					a.int("sum_period"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "TRENDFLEX", Doc: "Ehlers TrendFlex: SSF-prefiltered slope normalised by its rolling RMS.",
			Series: []string{"source"},
			Params: []Param{{"period", 20}},
			Run:    period(talib.TRENDFLEXFn),
		},
		Def{
			ID: "TRIX", Doc: "1-day ROC of triple-smoothed EMA",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.TRIXFn),
		},
		Def{
			ID: "TSI", Doc: "True Strength Index. Returns tsi and an EMA-smoothed signal.",
			Series: []string{"source"},
			Params: []Param{{"long_period", 25}, {"short_period", 13}, {"signal_period", 13}},
			Run: func(a args) outputs {
				v := a.series("source")
				r := a.int("long_period")
				s := a.int("short_period")
				sg := a.int("signal_period")
				t, sig := talib.TSIFn(v, r, s, sg)
				return outputs{"": t, "signal": sig}
			},
		},
		Def{
			ID: "ULTOSC", Doc: "Ultimate Oscillator",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period1", 7}, {"period2", 14}, {"period3", 28}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p1 := a.int("period1")
				p2 := a.int("period2")
				p3 := a.int("period3")
				out := talib.ULTOSCFn(h, l, c, p1, p2, p3)
				return outputs{"": out}
			},
		},
		Def{
			ID: "VORTEX", Doc: "Vortex Indicator: VI+ and VI− over the look-back period.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				p := a.int("period")
				vip, vim := talib.VORTEXFn(h, l, c, p)
				return outputs{"vi_plus": vip, "vi_minus": vim}
			},
		},
		Def{
			ID: "VORTEXDIFF", Doc: "Vortex spread: VI+ - VI- over `period` bars.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.VORTEXDIFFFn),
		},
		Def{
			ID: "WILLR", Doc: "Williams' %R",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.WILLRFn),
		},
		Def{
			ID: "WMADIFF", Doc: "WMA(real, fast) - WMA(real, slow). WMA-based MACD-line analogue.",
			Series: []string{"source"},
			Params: []Param{{"fast_period", 12}, {"slow_period", 26}},
			Run: func(a args) outputs {
				v := a.series("source")
				out := talib.WMADIFFFn(v,
					a.int("fast_period"),
					a.int("slow_period"),
				)
				return outputs{"": out}
			},
		},
		Def{
			ID: "WT", Doc: "LazyBear Wave Trend Oscillator. Returns wt1 and wt2 (SMA(wt1, 4)).",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"n1", 10}, {"n2", 21}},
			Run: func(a args) outputs {
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				w1, w2 := talib.WTFn(h, l, c,
					a.int("n1"),
					a.int("n2"),
				)
				return outputs{"wt1": w1, "wt2": w2}
			},
		},
	)
}
