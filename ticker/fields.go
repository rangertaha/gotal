// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package ticker

import (
	"maps"
	"slices"

	"github.com/rangertaha/gotal"
)

type fields map[string]vector

// Get returns the values of a field, or nil when there is no such field.
func (f fields) Get(name string) gotal.Vector {
	if v, ok := f[name]; ok {
		return v
	}
	return nil
}

func (f fields) Set(name string, values []float64) { f[name] = values }
func (f fields) Delete(name string)                { delete(f, name) }
func (f fields) Len() int                          { return len(f) }
func (f fields) Names() []string                   { return slices.Sorted(maps.Keys(f)) }

// Filter returns the named fields that exist.
func (f fields) Filter(names ...string) gotal.Fields { return filter(f, names) }

type tags map[string]string

func (t tags) Get(name string) string { return t[name] }
func (t tags) Set(name, value string) { t[name] = value }
func (t tags) Delete(name string)     { delete(t, name) }
func (t tags) Len() int               { return len(t) }
func (t tags) Names() []string        { return slices.Sorted(maps.Keys(t)) }

// Values returns the values in the order of Names.
func (t tags) Values() []string {
	out := make([]string, 0, len(t))
	for _, name := range t.Names() {
		out = append(out, t[name])
	}
	return out
}

// Filter returns the named tags that exist.
func (t tags) Filter(names ...string) gotal.Tags { return filter(t, names) }

func filter[M ~map[string]V, V any](m M, names []string) M {
	out := M{}
	for _, name := range names {
		if v, ok := m[name]; ok {
			out[name] = v
		}
	}
	return out
}
