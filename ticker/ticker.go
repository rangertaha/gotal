// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Package ticker has the series that indicators run on: ticks in time order,
// with the fields that indicators add.
package ticker

import (
	"cmp"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/rangertaha/gotal"
	"github.com/rangertaha/gotal/internal/plot"
)

// Ticker implements gotal.TimeSeries.
type Ticker struct {
	name   string
	tags   tags
	fields fields
	ticks  []gotal.Tick
}

// Option changes a Ticker, see New.
type Option func(*Ticker) error

// WithName sets the name.
func WithName(name string) Option {
	return func(s *Ticker) error { s.name = name; return nil }
}

// WithTags adds tags.
func WithTags(t map[string]string) Option {
	return func(s *Ticker) error { maps.Copy(s.tags, t); return nil }
}

// WithTicks adds ticks.
func WithTicks(ticks ...gotal.Tick) Option {
	return func(s *Ticker) error { return s.Add(ticks...) }
}

// WithColumns adds one tick for each value of the columns, step apart. All
// columns must have the same length.
func WithColumns(start time.Time, step time.Duration, columns map[string][]float64) Option {
	return func(s *Ticker) error {
		n := -1
		for name, c := range columns {
			if n >= 0 && len(c) != n {
				return fmt.Errorf("ticker: column %q has %d values, others have %d", name, len(c), n)
			}
			n = len(c)
		}
		ticks := make([]gotal.Tick, max(n, 0))
		for i := range ticks {
			f := make(map[string]float64, len(columns))
			for name, c := range columns {
				f[name] = c[i]
			}
			ticks[i] = gotal.NewTick(start.Add(time.Duration(i)*step), f)
		}
		return s.Add(ticks...)
	}
}

// New returns a series with the given options.
func New(name string, options ...Option) (*Ticker, error) {
	t := &Ticker{name: name, tags: tags{}, fields: fields{}}
	if err := t.With(options...); err != nil {
		return nil, err
	}
	return t, nil
}

// With applies more options.
func (s *Ticker) With(options ...Option) error {
	for _, option := range options {
		if err := option(s); err != nil {
			return err
		}
	}
	return nil
}

func (s *Ticker) Name() string { return s.name }

// Tags returns all tags, or a copy with only the named ones.
func (s *Ticker) Tags(names ...string) gotal.Tags {
	if len(names) == 0 {
		return s.tags
	}
	return s.tags.Filter(names...)
}

// Fields returns the fields that indicators have added, or a copy with only
// the named ones. The fields of the ticks are not in it, see Column.
func (s *Ticker) Fields(names ...string) gotal.Fields {
	if len(names) == 0 {
		return s.fields
	}
	return s.fields.Filter(names...)
}

// Column returns a field that an indicator has added or one of the ticks, with
// NaN for ticks without it. It is nil when there is no such field.
func (s *Ticker) Column(name string) []float64 {
	if v, ok := s.fields[name]; ok {
		return slices.Clone(v)
	}
	out := make([]float64, len(s.ticks))
	found := false
	for i, t := range s.ticks {
		out[i] = math.NaN()
		if v, ok := t.Fields(name); ok {
			out[i], found = v[name], true
		}
	}
	if !found {
		return nil
	}
	return out
}

func (s *Ticker) Ticks() []gotal.Tick { return s.ticks }
func (s *Ticker) IsEmpty() bool       { return len(s.ticks) == 0 }
func (s *Ticker) Len() int            { return len(s.ticks) }

// Add adds ticks and sorts them by time. Fields that indicators have added are
// dropped, because they don't have the new ticks.
func (s *Ticker) Add(ticks ...gotal.Tick) error {
	if slices.Contains(ticks, nil) {
		return errors.New("ticker: the tick is nil")
	}
	if len(ticks) == 0 {
		return nil
	}
	s.ticks = append(slices.Clip(s.ticks), ticks...)
	slices.SortStableFunc(s.ticks, func(a, b gotal.Tick) int { return a.Time().Compare(b.Time()) })
	clear(s.fields)
	return nil
}

// At returns the tick at index, or nil.
func (s *Ticker) At(index int) gotal.Tick {
	if index < 0 || index >= len(s.ticks) {
		return nil
	}
	return s.ticks[index]
}

// First returns the oldest tick, or nil.
func (s *Ticker) First() gotal.Tick { return s.At(0) }

// Last returns the newest tick, or nil.
func (s *Ticker) Last() gotal.Tick { return s.At(len(s.ticks) - 1) }

// Range returns a copy with the ticks from start up to end, and their fields.
func (s *Ticker) Range(start, end int) (*Ticker, error) {
	if start < 0 || end > len(s.ticks) || start > end {
		return nil, fmt.Errorf("ticker: range %d to %d is outside of 0 to %d", start, end, len(s.ticks))
	}
	out := &Ticker{name: s.name, tags: maps.Clone(s.tags), fields: fields{}, ticks: slices.Clone(s.ticks[start:end])}
	for name, v := range s.fields {
		out.fields[name] = slices.Clone(v[min(start, len(v)):min(end, len(v))])
	}
	return out, nil
}

// Print writes the series to stdout as CSV, under a line with its name.
func (s *Ticker) Print() {
	fmt.Printf("# %s (%d ticks)\n", s.name, len(s.ticks))
	_ = s.Write(os.Stdout)
}

// Save writes the series to a CSV file.
func (s *Ticker) Save(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	return cmp.Or(s.Write(f), f.Close())
}

// Write writes the series as CSV: the time, the fields of the ticks and the
// fields that indicators have added. An added field wins over one of the ticks
// with the same name. Missing values are empty.
func (s *Ticker) Write(w io.Writer) error {
	seen := map[string]bool{}
	for _, t := range s.ticks {
		f, _ := t.Fields()
		for name := range f {
			seen[name] = true
		}
	}
	names := slices.Sorted(maps.Keys(seen))
	columns := make([][]float64, 0, len(names)+len(s.fields))
	for _, name := range names {
		columns = append(columns, s.Column(name))
	}
	for _, name := range s.fields.Names() {
		if !seen[name] {
			names, columns = append(names, name), append(columns, s.fields[name])
		}
	}

	out := csv.NewWriter(w)
	_ = out.Write(append([]string{"time"}, names...)) // Error has it
	for i, t := range s.ticks {
		row := []string{t.Time().UTC().Format(time.RFC3339Nano)}
		for _, c := range columns {
			cell := ""
			if i < len(c) && !math.IsNaN(c[i]) {
				cell = strconv.FormatFloat(c[i], 'f', -1, 64)
			}
			row = append(row, cell)
		}
		_ = out.Write(row)
	}
	out.Flush()
	return out.Error()
}

// Plot returns a chart of the named fields, or of all that indicators have added.
func (s *Ticker) Plot(names ...string) gotal.Plot {
	if len(names) == 0 {
		names = s.fields.Names()
	}
	x := make([]time.Time, len(s.ticks))
	for i, t := range s.ticks {
		x[i] = t.Time()
	}
	lines := make([]plot.Line, len(names))
	for i, name := range names {
		lines[i] = plot.Line{Name: name, Values: s.Column(name)}
	}
	return plot.New(s.name, x, lines)
}

var _ gotal.TimeSeries = (*Ticker)(nil)
