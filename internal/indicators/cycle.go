// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators

import "github.com/rangertaha/gotal/internal/talib"

func init() {
	add(CYCLE,
		Def{
			ID: "CYBERCYCLE", Doc: "Ehlers Cyber Cycle: dominant cycle component of a smoothed price series.",
			Series: []string{"source"},
			Params: []Param{{"alpha", 0.07}},
			Run: func(a args) outputs {
				v := a.series("source")
				alpha := a.float("alpha")
				out := talib.CYBERCYCLEFn(v, alpha)
				return outputs{"": out}
			},
		},
		Def{
			ID: "DECYCLER", Doc: "Ehlers High-Pass Decycler: low-pass component (real - HP). Removes cycles shorter than `period`.",
			Series: []string{"source"},
			Params: []Param{{"period", 50}},
			Run:    period(talib.DECYCLERFn),
		},
		Def{
			ID: "HT_DCPERIOD", Doc: "Hilbert Transform Dominant Cycle Period",
			Series: []string{"source"},
			Run:    real(talib.HTDCPERIODFn),
		},
		Def{
			ID: "HT_DCPHASE", Doc: "Hilbert Transform Dominant Cycle Phase",
			Series: []string{"source"},
			Run:    real(talib.HTDCPHASEFn),
		},
		Def{
			ID: "HT_PHASOR", Doc: "Hilbert Transform Phasor (in_phase, quadrature).",
			Series: []string{"source"},
			Run: func(a args) outputs {
				v := a.series("source")
				i, q := talib.HTPHASORFn(v)
				return outputs{"in_phase": i, "quadrature": q}
			},
		},
		Def{
			ID: "HT_SINE", Doc: "Hilbert Transform SineWave (sine, lead_sine).",
			Series: []string{"source"},
			Run: func(a args) outputs {
				v := a.series("source")
				s, ls := talib.HTSINEFn(v)
				return outputs{"sine": s, "lead_sine": ls}
			},
		},
		Def{
			ID: "HT_TRENDMODE", Doc: "Hilbert Transform trend/cycle mode",
			Series: []string{"source"},
			Run:    real(talib.HTTRENDMODEFn),
		},
	)
}
