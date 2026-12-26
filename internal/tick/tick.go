// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Package tick has the values of one moment or bar.
package tick

import (
	"maps"
	"time"

	"github.com/rangertaha/gotal/internal"
)

// Tick implements gotal.Tick. It doesn't change after it is made.
type Tick struct {
	time     time.Time
	duration time.Duration
	fields   map[string]float64
	signals  map[string]float64
	tags     map[string]string
}

// NewTick returns a tick. A duration above 0 rounds the time down to a multiple
// of it.
func NewTick(t time.Time, duration time.Duration, fields, signals map[string]float64, tags map[string]string) *Tick {
	if duration > 0 {
		t = t.Truncate(duration)
	}
	return &Tick{time: t, duration: duration, fields: fields, signals: signals, tags: tags}
}

// WithSignals returns a copy of src with more signals. New values win.
func WithSignals(src internal.Tick, signals map[string]float64) *Tick {
	if src == nil {
		return nil
	}
	fields, _ := src.Fields()
	tags, _ := src.Tags()
	old, _ := src.Signals()
	all := make(map[string]float64, len(old)+len(signals))
	maps.Copy(all, old)
	maps.Copy(all, signals)
	return &Tick{
		time: src.Time(), duration: src.Duration(),
		fields: maps.Clone(fields), signals: all, tags: maps.Clone(tags),
	}
}

func (t *Tick) Time() time.Time         { return t.time }
func (t *Tick) Duration() time.Duration { return t.duration }

// Fields returns the named fields, or all without names. It is false when one
// is missing.
func (t *Tick) Fields(names ...string) (map[string]float64, bool) { return pick(t.fields, names) }

// Signals returns the named values that indicators have added, or all.
func (t *Tick) Signals(names ...string) (map[string]float64, bool) { return pick(t.signals, names) }

// Tags returns the named tags, or all.
func (t *Tick) Tags(names ...string) (map[string]string, bool) { return pick(t.tags, names) }

func pick[V any](from map[string]V, names []string) (map[string]V, bool) {
	if len(names) == 0 {
		return from, true
	}
	out := make(map[string]V, len(names))
	for _, name := range names {
		v, ok := from[name]
		if !ok {
			return out, false
		}
		out[name] = v
	}
	return out, true
}

var _ internal.Tick = (*Tick)(nil)
