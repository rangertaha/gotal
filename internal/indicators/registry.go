// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

// Package indicators has the list of all indicators, with their arguments, and
// runs them on series and streams.
package indicators

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/rangertaha/gotal/internal"
	"github.com/rangertaha/gotal/internal/config"
)

// GroupType names a group of indicators.
type GroupType string

const (
	OVERLAP       GroupType = "overlap"
	MOMENTUM      GroupType = "momentum"
	TREND         GroupType = "trend"
	VOLATILITY    GroupType = "volatility"
	VOLUME        GroupType = "volume"
	CYCLE         GroupType = "cycle"
	PATTERN       GroupType = "pattern"
	PRICE         GroupType = "price"
	STATISTIC     GroupType = "statistic"
	MATHOP        GroupType = "mathop"
	MATHTRANSFORM GroupType = "mathtransform"
	SIGNAL        GroupType = "signal"
)

// Groups are all groups, in the order they are documented.
var Groups = []GroupType{
	OVERLAP, MOMENTUM, TREND, VOLATILITY, VOLUME, CYCLE, PATTERN, PRICE,
	STATISTIC, MATHOP, MATHTRANSFORM, SIGNAL,
}

// Param is a numeric or text argument and its default. The type of the default
// is the type of the argument: int, float64 or string.
type Param struct {
	Name    string
	Default any
}

// Def describes an indicator.
type Def struct {
	ID  string
	Doc string
	// Name is the name of the output, the id in lower case when empty.
	Name  string
	Group GroupType
	// Series are the fields it reads. "source", "source1" and "source2" are
	// options with the name of a field, the others are read from the field
	// with their own name.
	Series []string
	// Source is the default of the "source" option, "close" when empty.
	Source string
	Params []Param
	// Positions is set when the outputs are positions in the series.
	Positions bool
	// Run returns the outputs by suffix, "" is the main one.
	Run func(args) outputs
}

type outputs map[string][]float64

var registry = map[string]*Def{}

func add(g GroupType, defs ...Def) {
	for _, d := range defs {
		key := strings.ToLower(d.ID)
		if _, dup := registry[key]; dup {
			panic(fmt.Sprintf("indicators: %s is registered twice", d.ID))
		}
		d.Group = g
		registry[key] = &d
	}
}

// Lookup returns the definition of an indicator. Case doesn't matter.
func Lookup(id string) (*Def, bool) {
	d, ok := registry[strings.ToLower(id)]
	return d, ok
}

// All returns the ids of all indicators, sorted.
func All() []string {
	return slices.Sorted(maps.Keys(registry))
}

// Group returns the ids of the indicators in a group, sorted.
func Group(g GroupType) []string {
	var ids []string
	for id, d := range registry {
		if d.Group == g {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

// New returns the indicator with the given id and options.
func New(id string, opts ...internal.ConfigOption) (internal.Indicator, error) {
	d, ok := Lookup(id)
	if !ok {
		return nil, fmt.Errorf("gotal: there is no indicator %q", id)
	}
	return newIndicator(d, opts)
}

// Func returns the batch function of an indicator. An unknown id is an error
// when it is called.
func Func(id string) internal.IndicatorFunc {
	return func(ts internal.TimeSeries, opts ...internal.ConfigOption) (internal.TimeSeries, error) {
		ind, err := New(id, opts...)
		if err != nil {
			return nil, err
		}
		return ind.Compute(ts)
	}
}

// Run runs the indicators in ids. The ones that need a field ts doesn't have are
// left out, and so are options an indicator doesn't have. It is an error when
// that leaves nothing, and for a wrong value or an option none of them has.
func Run(ts internal.TimeSeries, ids []string, opts ...internal.ConfigOption) (internal.TimeSeries, error) {
	if ts == nil {
		return nil, errors.New("gotal: the series is nil")
	}
	conf, err := config.New(opts...)
	if err != nil {
		return nil, fmt.Errorf("gotal: %w", err)
	}
	used := map[string]bool{}
	list := make([]*indicator, 0, len(ids))
	for _, id := range ids {
		d, ok := Lookup(id)
		if !ok {
			return nil, fmt.Errorf("gotal: there is no indicator %q", id)
		}
		ind, err := newIndicator(d, opts, ignoreUnknown)
		if err != nil {
			return nil, err
		}
		for _, o := range d.Options() {
			used[o] = true
		}
		list = append(list, ind)
	}
	for _, key := range conf.Keys() {
		k := strings.ToLower(key)
		if k == "name" {
			return nil, errors.New("gotal: name can't be used for a group, all outputs would have the same one")
		}
		if !used[k] && !used[aliases[k]] {
			return nil, fmt.Errorf("gotal: no indicator in the group has the option %q", key)
		}
	}
	// The inputs are read before anything is added, so an output doesn't
	// become the input of a later indicator.
	var missing error
	results := make([]map[string][]float64, 0, len(list))
	for _, ind := range list {
		out, err := ind.compute(ts)
		if errors.Is(err, errMissing) {
			missing = err
			continue
		}
		if err != nil {
			return nil, err
		}
		results = append(results, out)
	}
	if len(results) == 0 && missing != nil {
		return nil, missing
	}
	for _, out := range results {
		for name, values := range out {
			ts.Fields().Set(name, values)
		}
	}
	return ts, nil
}
