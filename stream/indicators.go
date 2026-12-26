// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package stream

import (
	"github.com/rangertaha/gotal"
	"github.com/rangertaha/gotal/internal/indicators"
)

// Apply runs ind on every tick of in, and adds its values as signals. The
// stream ends when ind returns an error.
func Apply(in gotal.Stream, ind gotal.Indicator) *Stream {
	name := ""
	if n, ok := in.(interface{ Name() string }); ok {
		name = n.Name()
	}
	return start(name, in, func(s *Stream) {
		s.forward(in.Ticks(), in.Errors(), func(t gotal.Tick) bool {
			t, err := ind.Process(t)
			if err != nil {
				s.fail(err)
				in.Close()
				return false
			}
			return s.emit(t)
		})
	})
}

// Run runs the indicator with the given id on every tick of in. An id or option
// that doesn't exist ends the stream with an error.
func Run(in gotal.Stream, id string, opts ...gotal.ConfigOption) *Stream {
	ind, err := indicators.New(id, opts...)
	if err != nil {
		return start(id, in, func(s *Stream) {
			s.fail(err)
			in.Close()
		})
	}
	return Apply(in, ind)
}

// EMA runs the exponential moving average.
func EMA(in gotal.Stream, opts ...gotal.ConfigOption) *Stream { return Run(in, "EMA", opts...) }

// SMA runs the simple moving average.
func SMA(in gotal.Stream, opts ...gotal.ConfigOption) *Stream { return Run(in, "SMA", opts...) }

// Ema is EMA with its arguments. An alpha of 0 is the default of the period.
func Ema(in gotal.Stream, period int, alpha float64) *Stream {
	return EMA(in, gotal.With("period", period), gotal.With("alpha", alpha))
}

// Sma is SMA with its arguments.
func Sma(in gotal.Stream, period int) *Stream { return SMA(in, gotal.With("period", period)) }
