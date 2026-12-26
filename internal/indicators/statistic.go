// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators

import "github.com/rangertaha/gotal/internal/talib"

func init() {
	add(STATISTIC,
		Def{
			ID: "BETA", Doc: "Beta",
			Series: []string{"source1", "source2"},
			Params: []Param{{"period", 5}},
			Run:    twoPeriod(talib.BETAFn),
		},
		Def{
			ID: "BSTS", Doc: "Structural time series with a local linear trend, fitted with a Kalman filter. Returns the level and slope of each bar. The fit uses the whole series, so early bars depend on later ones.",
			Series: []string{"source"},
			Params: []Param{{"max_iter", 200}},
			Run: func(a args) outputs {
				v := a.series("source")
				return bsts(v, a.int("max_iter"))
			},
		},
		Def{
			ID: "CORREL", Doc: "Pearson's correlation",
			Series: []string{"source1", "source2"},
			Params: []Param{{"period", 30}},
			Run:    twoPeriod(talib.CORRELFn),
		},
		Def{
			ID: "ENTROPY", Doc: "Shannon entropy (natural log) of the sliding window normalised to a probability distribution. Negative or zero values contribute nothing.",
			Series: []string{"source"},
			Params: []Param{{"period", 10}},
			Run:    period(talib.ENTROPYFn),
		},
		Def{
			ID: "HMM", Doc: "Hidden Markov model of the log returns. Returns the most likely state of each bar, 0 has the lowest mean return. The fit uses the whole series, so early bars depend on later ones.",
			Series: []string{"source"},
			Params: []Param{{"num_states", 2}, {"max_iter", 15}},
			Run: func(a args) outputs {
				v := a.series("source")
				return hmm(v, a.int("num_states"), a.int("max_iter"))
			},
		},
		Def{
			ID: "KURTOSIS", Doc: "Rolling sample excess kurtosis over `period` bars: m4/m2² - 3.",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.KURTOSISFn),
		},
		Def{
			ID: "LINEARREG", Doc: "Linear Regression",
			Series: []string{"source"},
			Params: []Param{{"period", 14}},
			Run:    period(talib.LINEARREGFn),
		},
		Def{
			ID: "LINEARREG_ANGLE", Doc: "Linear Regression Angle (deg)",
			Series: []string{"source"},
			Params: []Param{{"period", 14}},
			Run:    period(talib.LINEARREGANGLEFn),
		},
		Def{
			ID: "LINEARREG_INTERCEPT", Doc: "Linear Regression Intercept",
			Series: []string{"source"},
			Params: []Param{{"period", 14}},
			Run:    period(talib.LINEARREGINTERCEPTFn),
		},
		Def{
			ID: "LINEARREG_SLOPE", Doc: "Linear Regression Slope",
			Series: []string{"source"},
			Params: []Param{{"period", 14}},
			Run:    period(talib.LINEARREGSLOPEFn),
		},
		Def{
			ID: "LINREGRESID", Doc: "Residuals from a rolling linear regression: real - LINREG(real, p).",
			Series: []string{"source"},
			Params: []Param{{"period", 20}},
			Run:    period(talib.LINREGRESIDFn),
		},
		Def{
			ID: "LOGRET", Doc: "Natural log return: ln(real[i] / real[i-period]).",
			Series: []string{"source"},
			Params: []Param{{"period", 1}},
			Run:    period(talib.LOGRETFn),
		},
		Def{
			ID: "MAD", Doc: "Mean Absolute Deviation around the rolling mean over `period` bars.",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.MADFn),
		},
		Def{
			ID: "MEDIAN", Doc: "Rolling median over `period` bars.",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.MEDIANFn),
		},
		Def{
			ID: "PCTRET", Doc: "Percent return: 100 * (real[i] - real[i-period]) / real[i-period].",
			Series: []string{"source"},
			Params: []Param{{"period", 1}},
			Run:    period(talib.PCTRETFn),
		},
		Def{
			ID: "QUANTILE", Doc: "Rolling quantile q, from 0 to 1, with linear interpolation.",
			Series: []string{"source"},
			Params: []Param{{"period", 30}, {"q", 0.5}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				q := a.float("q")
				out := talib.QUANTILEFn(v, p, q)
				return outputs{"": out}
			},
		},
		Def{
			ID: "RETZSCORE", Doc: "Rolling Z-score of one-bar percent returns.",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.RETURNZSCOREFn),
		},
		Def{
			ID: "SKEW", Doc: "Rolling sample skewness over `period` bars: m3 / m2^(3/2).",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.SKEWFn),
		},
		Def{
			ID: "SLOPEPCT", Doc: "100 * LINREG slope / LINREG value over `period` bars. Comparable across instruments.",
			Series: []string{"source"},
			Params: []Param{{"period", 20}},
			Run:    period(talib.SLOPEPCTFn),
		},
		Def{
			ID: "STDDEV", Doc: "Standard deviation",
			Series: []string{"source"},
			Params: []Param{{"period", 5}, {"nbdev", 1.0}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				nd := a.float("nbdev")
				out := talib.STDDEVFn(v, p, nd)
				return outputs{"": out}
			},
		},
		Def{
			ID: "TSF", Doc: "Time Series Forecast",
			Series: []string{"source"},
			Params: []Param{{"period", 14}},
			Run:    period(talib.TSFFn),
		},
		Def{
			ID: "VARIANCE", Doc: "Variance",
			Series: []string{"source"},
			Params: []Param{{"period", 5}},
			Run:    period(talib.VARFn),
		},
		Def{
			ID: "ZSCORE", Doc: "Rolling Z-score: (real - SMA(real,p)) / STDDEV(real,p).",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.ZSCOREFn),
		},
	)
}
