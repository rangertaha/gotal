// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/rangertaha/gotal/internal"
	"github.com/rangertaha/gotal/internal/config"
	"github.com/rangertaha/gotal/internal/talib"
)

// aliases are shorter names of arguments.
var aliases = map[string]string{
	"fast":       "fast_period",
	"slow":       "slow_period",
	"signal":     "signal_period",
	"timeperiod": "period",
	"length":     "period",
}

// args are the checked arguments of one run.
type args struct {
	values map[string]any
	in     map[string][]float64
}

func (a args) series(name string) []float64 { return a.in[name] }
func (a args) int(name string) int          { return a.values[name].(int) }
func (a args) float(name string) float64    { return a.values[name].(float64) }

func (a args) ma(name string) talib.MaType {
	t, _ := talib.MaTypeFromString(a.values[name].(string)) // checked by newArgs
	return t
}

type mode bool

const ignoreUnknown mode = true

// newArgs checks the options of d. It returns the numeric arguments and the
// field each series is read from.
func (d *Def) newArgs(conf *config.Config, m mode) (values map[string]any, fields map[string]string, err error) {
	values, fields = map[string]any{}, map[string]string{}
	for _, p := range d.Params {
		values[p.Name] = p.Default
	}
	for _, s := range d.Series {
		fields[s] = d.field(s)
	}

	set := map[string]bool{}
	for _, name := range conf.Keys() {
		key := strings.ToLower(name)
		if _, ok := values[key]; !ok {
			if alias := aliases[key]; alias != "" {
				key = alias
			}
		}
		v := conf.Get(name)
		_, isParam := values[key]
		_, isSeries := fields[key]
		switch {
		case (isParam || isSeries) && set[key]:
			return nil, nil, fmt.Errorf("gotal: %s has %q twice", d.ID, key)
		case isParam:
			if values[key], err = convert(values[key], v); err != nil {
				return nil, nil, fmt.Errorf("gotal: %s: %s %w", d.ID, key, err)
			}
		case isSeries:
			field, ok := v.(string)
			if !ok || field == "" {
				return nil, nil, fmt.Errorf("gotal: %s: %s is %v, it must be the name of a field", d.ID, key, v)
			}
			fields[key] = field
		case key == "name" || m == ignoreUnknown:
		default:
			return nil, nil, fmt.Errorf("gotal: %s has no option %q, it has %s", d.ID, name, strings.Join(d.Options(), ", "))
		}
		set[key] = true
	}
	for name, v := range values {
		if s, ok := v.(string); ok {
			if _, err := talib.MaTypeFromString(s); err != nil {
				return nil, nil, fmt.Errorf("gotal: %s: %s: %w", d.ID, name, err)
			}
		}
	}
	if a, ok := values["alpha"].(float64); ok && d.ID == "EMA" && (a < 0 || a > 1) {
		return nil, nil, fmt.Errorf("gotal: EMA: alpha is %v, it must be from 0 to 1", a)
	}
	return values, fields, nil
}

// field is the field that series s is read from by default.
func (d *Def) field(s string) string {
	switch s {
	case "source":
		if d.Source != "" {
			return d.Source
		}
		return "close"
	case "source1":
		if d.Group == MATHOP {
			return "high"
		}
		return "close"
	case "source2":
		switch {
		case d.Group == MATHOP:
			return "low"
		case d.ID == "MANSFIELD":
			return "benchmark"
		}
		return "open"
	}
	return s
}

// Options are the names of the options d has.
func (d *Def) Options() []string {
	names := []string{"name"}
	names = append(names, d.Series...)
	for _, p := range d.Params {
		names = append(names, p.Name)
	}
	return names
}

// convert returns v with the type of def.
func convert(def, v any) (any, error) {
	if _, ok := def.(string); ok {
		s, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("is %v, it must be text", v)
		}
		return s, nil
	}
	f, ok := config.Number(v)
	if !ok || math.IsNaN(f) || math.IsInf(f, 0) {
		return nil, fmt.Errorf("is %v, it must be a number", v)
	}
	if _, ok := def.(float64); ok {
		return f, nil
	}
	if f != math.Trunc(f) || f < 1 || f > math.MaxInt32 {
		return nil, fmt.Errorf("is %v, it must be a whole number, 1 or more", v)
	}
	return int(f), nil
}

// errMissing is the error of a series without a field.
var errMissing = errors.New("the series doesn't have it")

// column returns the values of a field for all bars, with NaN where a bar
// doesn't have it. A field that an indicator has added wins over one of the bars.
func column(ts internal.TimeSeries, field string) ([]float64, bool) {
	ticks := ts.Ticks()
	if v := ts.Fields().Get(field); v != nil && len(v.Values()) == len(ticks) {
		return slices.Clone(v.Values()), true
	}
	out := make([]float64, len(ticks))
	found := false
	for i, t := range ticks {
		out[i] = math.NaN()
		if v, ok := value(t, field); ok {
			out[i], found = v, true
		}
	}
	return out, found
}

// value returns a signal that an indicator has added to t, or a field of t.
func value(t internal.Tick, field string) (float64, bool) {
	if v, ok := t.Signals(field); ok {
		return v[field], true
	}
	if v, ok := t.Fields(field); ok {
		return v[field], true
	}
	return 0, false
}
