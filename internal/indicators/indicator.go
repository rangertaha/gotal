// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/rangertaha/gotal/internal"
	"github.com/rangertaha/gotal/internal/config"
	"github.com/rangertaha/gotal/internal/tick"
)

// indicator runs a Def on a series, or on a stream one tick at a time.
type indicator struct {
	def    *Def
	name   string
	values map[string]any
	fields map[string]string

	// Bars seen by Process, by series.
	seen  map[string][]float64
	ready bool
	step  stepper
}

// stepper computes the next value of an indicator without the bars before it.
type stepper interface {
	next(x float64) float64
	reset()
}

func newIndicator(d *Def, opts []internal.ConfigOption, m ...mode) (*indicator, error) {
	conf, err := config.New(opts...)
	if err != nil {
		return nil, fmt.Errorf("gotal: %s: %w", d.ID, err)
	}
	i := &indicator{def: d, name: cmp.Or(conf.GetStr("name"), d.Name, strings.ToLower(d.ID))}
	if i.values, i.fields, err = d.newArgs(conf, len(m) > 0 && m[0]); err != nil {
		return nil, err
	}
	i.step = i.newStepper()
	return i, i.Reset()
}

// Reset forgets the ticks that Process has seen.
func (i *indicator) Reset() error {
	i.seen, i.ready = map[string][]float64{}, false
	if i.step != nil {
		i.step.reset()
	}
	return nil
}

// Ready says if Process has seen enough ticks for a value.
func (i *indicator) Ready() bool { return i.ready }

// Compute adds the outputs to the fields of ts, and returns ts. Bars before the
// indicator has enough data are NaN, or 0 for signals and patterns.
func (i *indicator) Compute(ts internal.TimeSeries) (internal.TimeSeries, error) {
	if ts == nil {
		return nil, errors.New("gotal: the series is nil")
	}
	out, err := i.compute(ts)
	if err != nil {
		return nil, err
	}
	for name, values := range out {
		ts.Fields().Set(name, values)
	}
	return ts, nil
}

// compute returns the outputs by their full name.
func (i *indicator) compute(ts internal.TimeSeries) (map[string][]float64, error) {
	in := make(map[string][]float64, len(i.fields))
	for s, field := range i.fields {
		col, ok := column(ts, field)
		if !ok && ts.Len() > 0 {
			return nil, fmt.Errorf("gotal: %s needs the field %q, %w", i.def.ID, field, errMissing)
		}
		in[s] = col
	}
	res, err := i.run(in, ts.Len())
	if err != nil {
		return nil, err
	}
	out := make(map[string][]float64, len(res))
	for key, values := range res {
		out[i.output(key)] = values
	}
	return out, nil
}

// Process adds a tick, and returns it with the values for it as signals. Until
// there is enough data it returns the tick as it is.
//
// SMA and EMA take the same time for every tick. The others keep all ticks and
// compute them again each time.
func (i *indicator) Process(t internal.Tick) (internal.Tick, error) {
	if t == nil {
		return nil, errors.New("gotal: the tick is nil")
	}
	in := make(map[string]float64, len(i.fields))
	for s, field := range i.fields {
		v, ok := value(t, field)
		if !ok || math.IsNaN(v) || math.IsInf(v, 0) {
			if len(i.seen[s]) == 0 {
				return t, nil // an indicator before this one isn't ready
			}
			return nil, fmt.Errorf("gotal: %s needs the field %q, the tick at %s doesn't have it", i.def.ID, field, t.Time())
		}
		in[s] = v
	}
	signals := map[string]float64{}
	if i.step != nil {
		x := in["source"]
		i.seen["source"] = []float64{x}
		if v := i.step.next(x); !math.IsNaN(v) {
			signals[i.name] = v
		}
	} else {
		n := 0
		for s, v := range in {
			i.seen[s] = append(i.seen[s], v)
			n = len(i.seen[s])
		}
		out, err := i.run(i.seen, n)
		if err != nil {
			return nil, err
		}
		for key, values := range out {
			if v := values[n-1]; !math.IsNaN(v) {
				signals[i.output(key)] = v
			}
		}
	}
	if len(signals) == 0 {
		return t, nil
	}
	i.ready = true
	return tick.WithSignals(t, signals), nil
}

func (i *indicator) output(key string) string {
	if key == "" {
		return i.name
	}
	return i.name + "_" + key
}

// run computes n bars. Bars at the start that miss a value, like the ones of
// another indicator, are left out and are NaN in the outputs.
func (i *indicator) run(in map[string][]float64, n int) (outputs, error) {
	bad := func(v float64) bool { return math.IsNaN(v) || math.IsInf(v, 0) }
	skip := 0
	for _, s := range in {
		lead := 0
		for lead < len(s) && bad(s[lead]) {
			lead++
		}
		skip = max(skip, lead)
	}
	cut := make(map[string][]float64, len(in))
	for name, s := range in {
		cut[name] = s[skip:]
		for k, v := range cut[name] {
			if bad(v) {
				return nil, fmt.Errorf("gotal: %s: bar %d has no %q", i.def.ID, skip+k, i.fields[name])
			}
		}
	}
	res := i.def.Run(args{values: i.values, in: cut})
	for key, values := range res {
		if len(values) != n-skip {
			return nil, fmt.Errorf("gotal: %s has %d values for %d bars", i.def.ID, len(values), n-skip)
		}
		full := make([]float64, n)
		for k := range full {
			full[k] = math.NaN()
			if k < skip || bad(values[k-skip]) {
				continue
			}
			full[k] = values[k-skip]
			if i.def.Positions {
				full[k] += float64(skip)
			}
		}
		res[key] = full
	}
	return res, nil
}

var _ internal.Indicator = (*indicator)(nil)

func (i *indicator) newStepper() stepper {
	switch i.def.ID {
	case "SMA":
		return &smaStep{window: make([]float64, 0), period: i.values["period"].(int)}
	case "EMA":
		p := i.values["period"].(int)
		return &emaStep{period: p, alpha: emaAlpha(p, i.values["alpha"].(float64))}
	}
	return nil
}

type smaStep struct {
	period int
	window []float64
	at     int
	sum    float64
}

func (s *smaStep) reset() { s.window, s.at, s.sum = s.window[:0], 0, 0 }

func (s *smaStep) next(x float64) float64 {
	s.sum += x
	if len(s.window) < s.period {
		s.window = append(s.window, x)
	} else {
		s.sum -= s.window[s.at]
		s.window[s.at] = x
		s.at = (s.at + 1) % s.period
	}
	if len(s.window) < s.period {
		return math.NaN()
	}
	return s.sum / float64(s.period)
}

type emaStep struct {
	period int
	alpha  float64
	n      int
	value  float64
}

func (s *emaStep) reset() { s.n, s.value = 0, 0 }

func (s *emaStep) next(x float64) float64 {
	s.n++
	switch {
	case s.n < s.period:
		s.value += x
		return math.NaN()
	case s.n == s.period:
		s.value = (s.value + x) / float64(s.period)
	default:
		s.value += s.alpha * (x - s.value)
	}
	return s.value
}
