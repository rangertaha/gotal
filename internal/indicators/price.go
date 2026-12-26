// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators

import "github.com/rangertaha/gotal/internal/talib"

func init() {
	add(PRICE,
		Def{
			ID: "AVGPRICE", Doc: "(open+high+low+close)/4",
			Series: []string{"open", "high", "low", "close"},
			Run:    ohlc(talib.AVGPRICEFn),
		},
		Def{
			ID: "HEIKINASHI", Name: "ha", Doc: "Heikin-Ashi candles. Returns ha_open, ha_high, ha_low, ha_close.",
			Series: []string{"open", "high", "low", "close"},
			Run: func(a args) outputs {
				o := a.series("open")
				h := a.series("high")
				l := a.series("low")
				c := a.series("close")
				ho, hh, hl, hc := talib.HEIKINASHIFn(o, h, l, c)
				return outputs{
					"open":  ho,
					"high":  hh,
					"low":   hl,
					"close": hc,
				}
			},
		},
		Def{
			ID: "HLC3", Doc: "Typical Price: (high + low + close) / 3.",
			Series: []string{"high", "low", "close"},
			Run:    hlc(talib.HLC3Fn),
		},
		Def{
			ID: "MEDPRICE", Doc: "(high+low)/2",
			Series: []string{"high", "low"},
			Run:    hl(talib.MEDPRICEFn),
		},
		Def{
			ID: "MEDSMOOTH", Doc: "EMA-smoothed Median Price (h+l)/2 over `period` bars.",
			Series: []string{"high", "low"},
			Params: []Param{{"period", 14}},
			Run:    hlPeriod(talib.MEDPRICESMOOTHFn),
		},
		Def{
			ID: "OHLC4", Doc: "OHLC Average: (open + high + low + close) / 4.",
			Series: []string{"open", "high", "low", "close"},
			Run:    ohlc(talib.OHLC4Fn),
		},
		Def{
			ID: "TPSMOOTH", Doc: "EMA of Typical Price (HLC3).",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.TPSMOOTHFn),
		},
		Def{
			ID: "TYPPRICE", Doc: "(high+low+close)/3",
			Series: []string{"high", "low", "close"},
			Run:    hlc(talib.TYPPRICEFn),
		},
		Def{
			ID: "WCLPRICE", Doc: "(high+low+2*close)/4",
			Series: []string{"high", "low", "close"},
			Run:    hlc(talib.WCLPRICEFn),
		},
		Def{
			ID: "WCPSMOOTH", Doc: "EMA-smoothed Weighted Close Price (h+l+2c)/4.",
			Series: []string{"high", "low", "close"},
			Params: []Param{{"period", 14}},
			Run:    hlcPeriod(talib.WCPSMOOTHFn),
		},
	)
}
