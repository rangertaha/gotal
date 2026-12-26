// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators

import "github.com/rangertaha/gotal/internal/talib"

func init() {
	add(MATHTRANSFORM,
		Def{
			ID: "ACOS", Doc: "Vector Trigonometric ACos",
			Series: []string{"source"},
			Run:    real(talib.ACOSFn),
		},
		Def{
			ID: "ASIN", Doc: "Vector Trigonometric ASin",
			Series: []string{"source"},
			Run:    real(talib.ASINFn),
		},
		Def{
			ID: "ATAN", Doc: "Vector Trigonometric ATan",
			Series: []string{"source"},
			Run:    real(talib.ATANFn),
		},
		Def{
			ID: "CEIL", Doc: "Vector Ceil",
			Series: []string{"source"},
			Run:    real(talib.CEILFn),
		},
		Def{
			ID: "COS", Doc: "Vector Trigonometric Cos",
			Series: []string{"source"},
			Run:    real(talib.COSFn),
		},
		Def{
			ID: "COSH", Doc: "Vector Trigonometric Cosh",
			Series: []string{"source"},
			Run:    real(talib.COSHFn),
		},
		Def{
			ID: "EXP", Doc: "Vector Arithmetic Exp",
			Series: []string{"source"},
			Run:    real(talib.EXPFn),
		},
		Def{
			ID: "FLOOR", Doc: "Vector Floor",
			Series: []string{"source"},
			Run:    real(talib.FLOORFn),
		},
		Def{
			ID: "LN", Doc: "Vector Log Natural",
			Series: []string{"source"},
			Run:    real(talib.LNFn),
		},
		Def{
			ID: "LOG10", Doc: "Vector Log10",
			Series: []string{"source"},
			Run:    real(talib.LOG10Fn),
		},
		Def{
			ID: "SIN", Doc: "Vector Trigonometric Sin",
			Series: []string{"source"},
			Run:    real(talib.SINFn),
		},
		Def{
			ID: "SINH", Doc: "Vector Trigonometric Sinh",
			Series: []string{"source"},
			Run:    real(talib.SINHFn),
		},
		Def{
			ID: "SQRT", Doc: "Vector Square Root",
			Series: []string{"source"},
			Run:    real(talib.SQRTFn),
		},
		Def{
			ID: "TAN", Doc: "Vector Trigonometric Tan",
			Series: []string{"source"},
			Run:    real(talib.TANFn),
		},
		Def{
			ID: "TANH", Doc: "Vector Trigonometric Tanh",
			Series: []string{"source"},
			Run:    real(talib.TANHFn),
		},
	)
}
