// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators

import (
	"slices"

	"github.com/rangertaha/gotal/internal/talib"
)

// Values of the signal indicators, the same as candlestick patterns have.
const (
	buy  = 100
	sell = -100
)

// The defs are looked up when they are used, so the order of the files in this
// package doesn't matter.
func init() {
	hlcSeries := []string{"high", "low", "close"}
	source := []string{"source"}
	add(SIGNAL,
		// Buy when it gets oversold, sell when it gets overbought.
		Def{
			ID: "RSISIGNAL", Doc: "Buy when the RSI falls below lower, sell when it rises above upper.",
			Series: source, Params: []Param{{"period", 14}, {"upper", 70.0}, {"lower", 30.0}},
			Run: threshold("rsi"),
		},
		Def{
			ID: "MFISIGNAL", Doc: "Buy when the MFI falls below lower, sell when it rises above upper.",
			Series: []string{"high", "low", "close", "volume"}, Params: []Param{{"period", 14}, {"upper", 80.0}, {"lower", 20.0}},
			Run: threshold("mfi"),
		},
		Def{
			ID: "CCISIGNAL", Doc: "Buy when the CCI falls below lower, sell when it rises above upper.",
			Series: hlcSeries, Params: []Param{{"period", 14}, {"upper", 100.0}, {"lower", -100.0}},
			Run: threshold("cci"),
		},
		Def{
			ID: "WILLRSIGNAL", Doc: "Buy when Williams %R falls below lower, sell when it rises above upper.",
			Series: hlcSeries, Params: []Param{{"period", 14}, {"upper", -20.0}, {"lower", -80.0}},
			Run: threshold("willr"),
		},

		// Buy when it gets positive, sell when it gets negative.
		Def{
			ID: "MOMSIGNAL", Doc: "Buy when the momentum gets positive, sell when it gets negative.",
			Series: source, Params: []Param{{"period", 10}}, Run: zero("mom"),
		},
		Def{
			ID: "ROCSIGNAL", Doc: "Buy when the rate of change gets positive, sell when it gets negative.",
			Series: source, Params: []Param{{"period", 10}}, Run: zero("roc"),
		},
		Def{
			ID: "TRIXSIGNAL", Doc: "Buy when the TRIX gets positive, sell when it gets negative.",
			Series: source, Params: []Param{{"period", 30}}, Run: zero("trix"),
		},
		Def{
			ID: "PPOSIGNAL", Doc: "Buy when the PPO gets positive, sell when it gets negative.",
			Series: source, Params: []Param{{"fast_period", 12}, {"slow_period", 26}, {"matype", "SMA"}}, Run: zero("ppo"),
		},
		Def{
			ID: "CMOSIGNAL", Doc: "Buy when the CMO gets positive, sell when it gets negative.",
			Series: source, Params: []Param{{"period", 14}}, Run: zero("cmo"),
		},

		Def{
			ID: "MACDSIGNAL_CROSS", Name: "macdcross", Doc: "Buy when the MACD rises above its signal line, sell when it falls below.",
			Series: source, Params: []Param{{"fast_period", 12}, {"slow_period", 26}, {"signal_period", 9}},
			Run: func(a args) outputs {
				m, s, _ := talib.MACDFn(a.series("source"), a.int("fast_period"), a.int("slow_period"), a.int("signal_period"))
				return outputs{"": cross(m, s, s)}
			},
		},
		Def{
			ID: "STOCHSIGNAL", Name: "stochcross", Doc: "Buy when %K of the stochastic rises above %D, sell when it falls below.",
			Series: hlcSeries,
			Params: []Param{{"fast_k_period", 5}, {"slow_k_period", 3}, {"slow_k_matype", "SMA"}, {"slow_d_period", 3}, {"slow_d_matype", "SMA"}},
			Run: func(a args) outputs {
				out := registry["stoch"].Run(a)
				return outputs{"": cross(out["k"], out["d"], out["d"])}
			},
		},
		Def{
			ID: "ADXSIGNAL", Doc: "100 when the ADX rises above upper and a trend starts, -100 when it falls below lower and the trend is over.",
			Series: hlcSeries, Params: []Param{{"period", 14}, {"upper", 25.0}, {"lower", 20.0}},
			Run: func(a args) outputs {
				adx := registry["adx"].Run(a)[""]
				return outputs{"": cross(adx, level(adx, a.float("upper")), level(adx, a.float("lower")))}
			},
		},
	)
}

func threshold(id string) func(args) outputs {
	return func(a args) outputs {
		x := registry[id].Run(a)[""]
		out := cross(x, level(x, a.float("upper")), level(x, a.float("lower")))
		for i, v := range out {
			switch v { // above is overbought here
			case buy:
				out[i] = sell
			case sell:
				out[i] = buy
			}
		}
		return outputs{"": out}
	}
}

func zero(id string) func(args) outputs {
	return func(a args) outputs {
		x := registry[id].Run(a)[""]
		z := level(x, 0)
		return outputs{"": cross(x, z, z)}
	}
}

func level(x []float64, v float64) []float64 { return slices.Repeat([]float64{v}, len(x)) }

// cross is buy where x rises above the line above, sell where it falls below
// the line below, and 0 on all other bars.
func cross(x, above, below []float64) []float64 {
	out := make([]float64, len(x))
	for i := 1; i < len(x); i++ {
		switch {
		case x[i-1] <= above[i-1] && x[i] > above[i]:
			out[i] = buy
		case x[i-1] >= below[i-1] && x[i] < below[i]:
			out[i] = sell
		}
	}
	return out
}
