// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators

import "github.com/rangertaha/gotal/internal/talib"

func init() {
	add(MATHOP,
		Def{
			ID: "ADD", Doc: "Vector Add (a + b)",
			Series: []string{"source1", "source2"},
			Run:    two(talib.ADDFn),
		},
		Def{
			ID: "DIV", Doc: "Vector Div (a / b)",
			Series: []string{"source1", "source2"},
			Run:    two(talib.DIVFn),
		},
		Def{
			ID: "MAX", Doc: "Rolling maximum",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.MAXFn),
		},
		Def{
			ID: "MAXINDEX", Doc: "Index of rolling maximum",
			Series:    []string{"source"},
			Params:    []Param{{"period", 30}},
			Positions: true,
			Run:       period(talib.MAXINDEXFn),
		},
		Def{
			ID: "MIN", Doc: "Rolling minimum",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.MINFn),
		},
		Def{
			ID: "MININDEX", Doc: "Index of rolling minimum",
			Series:    []string{"source"},
			Params:    []Param{{"period", 30}},
			Positions: true,
			Run:       period(talib.MININDEXFn),
		},
		Def{
			ID: "MINMAX", Doc: "Rolling min and max. Returns min, max.",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				mn, mx := talib.MINMAXFn(v, p)
				return outputs{"min": mn, "max": mx}
			},
		},
		Def{
			ID: "MINMAXINDEX", Doc: "Indices of rolling min and max.",
			Series:    []string{"source"},
			Params:    []Param{{"period", 30}},
			Positions: true,
			Run: func(a args) outputs {
				v := a.series("source")
				p := a.int("period")
				mni, mxi := talib.MINMAXINDEXFn(v, p)
				return outputs{"min_idx": mni, "max_idx": mxi}
			},
		},
		Def{
			ID: "MULT", Doc: "Vector Mult (a * b)",
			Series: []string{"source1", "source2"},
			Run:    two(talib.MULTFn),
		},
		Def{
			ID: "SUB", Doc: "Vector Sub (a - b)",
			Series: []string{"source1", "source2"},
			Run:    two(talib.SUBFn),
		},
		Def{
			ID: "SUMWINDOW", Doc: "Rolling sum (TA-Lib SUM)",
			Series: []string{"source"},
			Params: []Param{{"period", 30}},
			Run:    period(talib.SUMWINDOWFn),
		},
	)
}
