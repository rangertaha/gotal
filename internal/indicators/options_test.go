// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators_test

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/rangertaha/gotal"
	"github.com/rangertaha/gotal/internal/indicators"
)

func TestOptions(t *testing.T) {
	nan := math.NaN()
	x := map[string][]float64{"close": {1, 2, 3, 4, 5}, "gap": {1, 2, nan, 4, 5}}
	tests := []struct {
		id   string
		opts []gotal.ConfigOption
		err  string
	}{
		{"sma", []gotal.ConfigOption{gotal.With("period", 2)}, ""},
		{"sma", []gotal.ConfigOption{gotal.With("Period", int64(2)), nil}, ""},
		{"sma", []gotal.ConfigOption{gotal.With("timeperiod", 2.0)}, ""},
		{"macd", []gotal.ConfigOption{gotal.With("fast", 2), gotal.With("slow", 3), gotal.With("signal", 2)}, ""},
		{"bbands", []gotal.ConfigOption{gotal.With("nbdevup", 1), gotal.With("matype", "ema")}, ""},
		{"nope", nil, `there is no indicator "nope"`},
		{"sma", []gotal.ConfigOption{gotal.With("perod", 2)}, "it has name, source, period"},
		{"sma", []gotal.ConfigOption{gotal.With("period", 0)}, "whole number"},
		{"sma", []gotal.ConfigOption{gotal.With("period", 2.5)}, "whole number"},
		{"sma", []gotal.ConfigOption{gotal.With("period", "2")}, "must be a number"},
		{"sma", []gotal.ConfigOption{gotal.With("period", nan)}, "must be a number"},
		{"sma", []gotal.ConfigOption{gotal.With("period", 2), gotal.With("length", 3)}, "twice"},
		{"sma", []gotal.ConfigOption{gotal.With("source", 3)}, "name of a field"},
		{"sma", []gotal.ConfigOption{gotal.With("source", "price")}, `needs the field "price"`},
		{"sma", []gotal.ConfigOption{gotal.With("source", "gap")}, "bar 2"},
		{"ema", []gotal.ConfigOption{gotal.With("alpha", 1.5)}, "from 0 to 1"},
		{"bbands", []gotal.ConfigOption{gotal.With("matype", "best")}, "unknown moving average"},
		{"bbands", []gotal.ConfigOption{gotal.With("matype", 1)}, "must be text"},
		{"sma", []gotal.ConfigOption{func(gotal.Configurator) error { return errors.New("mine") }}, "mine"},
	}
	for _, tt := range tests {
		_, err := gotal.Get(tt.id)(series(t, x), tt.opts...)
		switch {
		case tt.err == "" && err != nil:
			t.Errorf("%s: %v", tt.id, err)
		case tt.err != "" && (err == nil || !strings.Contains(err.Error(), tt.err)):
			t.Errorf("%s: the error is %v, want %q", tt.id, err, tt.err)
		}
	}
	if _, err := gotal.SMA(nil); err == nil {
		t.Error("a nil series is accepted")
	}
}

func TestAlpha(t *testing.T) {
	ts := series(t, map[string][]float64{"close": {2, 4, 8}})
	if _, err := gotal.Ema(ts, 1, 0.5); err != nil {
		t.Fatal(err)
	}
	if got := ts.Fields().Get("ema").Values(); !slices.Equal(got, []float64{2, 3, 5.5}) {
		t.Errorf("ema is %v", got)
	}
}

// The output of one indicator can be the input of another.
func TestChain(t *testing.T) {
	ts := prices(t, 60)
	if _, err := gotal.Rsi(ts, 14); err != nil {
		t.Fatal(err)
	}
	if _, err := gotal.SMA(ts, gotal.With("source", "rsi"), gotal.With("period", 5)); err != nil {
		t.Fatal(err)
	}
	if _, err := gotal.MAXINDEX(ts, gotal.With("source", "rsi"), gotal.With("period", 5)); err != nil {
		t.Fatal(err)
	}
	rsi, sma := ts.Fields().Get("rsi").Values(), ts.Fields().Get("sma").Values()
	want := (rsi[14] + rsi[15] + rsi[16] + rsi[17] + rsi[18]) / 5
	if !math.IsNaN(sma[17]) || math.Abs(sma[18]-want) > 1e-9 {
		t.Errorf("sma is %v, %v, want NaN, %v", sma[17], sma[18], want)
	}
	at := ts.Fields().Get("maxindex").Last()
	if want := slices.Max(rsi[55:]); rsi[int(at)] != want {
		t.Errorf("maxindex is %v, where rsi is %v, want %v", at, rsi[int(at)], want)
	}

	// The same with ticks.
	first, _ := gotal.New("rsi", gotal.With("period", 14))
	second, _ := gotal.New("sma", gotal.With("source", "rsi"), gotal.With("period", 5))
	for i, in := range ts.Ticks() {
		out, err := first.Process(in)
		if err != nil {
			t.Fatal(err)
		}
		if out, err = second.Process(out); err != nil {
			t.Fatal(err)
		}
		if v, ok := out.Signals("sma"); ok != (i >= 18) || ok && math.Abs(v["sma"]-sma[i]) > 1e-9 {
			t.Errorf("sma is %v for tick %d, want %v", v, i, sma[i])
		}
	}
}

func TestGroups(t *testing.T) {
	total := 0
	for _, g := range gotal.Groups() {
		total += len(gotal.Group(g))
	}
	if ids := gotal.List(); total != len(ids) || !slices.IsSorted(ids) {
		t.Errorf("groups have %d indicators, the list has %d", total, len(ids))
	}
	runs := map[string]gotal.IndicatorFunc{
		"overlap": gotal.Overlap, "momentum": gotal.Momentum, "trend": gotal.Trend, "volatility": gotal.Volatility,
		"volume": gotal.Volume, "cycle": gotal.Cycle, "pattern": gotal.Pattern, "price": gotal.Price,
		"statistic": gotal.Statistic, "mathop": gotal.MathOps, "mathtransform": gotal.MathTransforms, "signal": gotal.Signal,
	}
	for g, run := range runs {
		ts := prices(t, 60)
		var opts []gotal.ConfigOption
		if !slices.Contains([]string{"cycle", "pattern", "price", "mathtransform"}, g) {
			opts = append(opts, gotal.With("period", 7))
		} else if g == "cycle" {
			opts = append(opts, gotal.With("alpha", 0.1))
		}
		if _, err := run(ts, opts...); err != nil {
			t.Errorf("%s: %v", g, err)
		}
		if ts.Fields().Len() < len(gotal.Group(g)) {
			t.Errorf("%s has %d fields for %d indicators", g, ts.Fields().Len(), len(gotal.Group(g)))
		}
	}
	if _, err := gotal.RunAll(nil); err == nil {
		t.Error("a nil series is accepted")
	}
	// Without a volume and candles there are still the others.
	ts := series(t, map[string][]float64{"close": slices.Repeat([]float64{1, 2}, 40)})
	if _, err := gotal.RunAll(ts); err != nil {
		t.Fatal(err)
	}
	if ts.Fields().Get("rsi") == nil || ts.Fields().Get("obv") != nil {
		t.Errorf("the fields are %v", ts.Fields().Names())
	}
	if _, err := indicators.Run(ts, []string{"nope"}); err == nil {
		t.Error("an unknown id is accepted")
	}
	for name, opt := range map[string]gotal.ConfigOption{
		"a wrong period": gotal.With("period", 0), "a misspelled option": gotal.With("perod", 5),
		"the same name for all": gotal.With("name", "x"), "a missing source": gotal.With("source", "nope"),
	} {
		ts := series(t, map[string][]float64{"close": {1, 2, 3}})
		if _, err := gotal.MathTransforms(ts, opt); err == nil {
			t.Errorf("%s is accepted", name)
		}
	}
	gap := series(t, map[string][]float64{"close": {1, math.NaN(), 3}})
	if _, err := gotal.Statistic(gap); err == nil {
		t.Error("a gap in the prices is accepted")
	}
}

func TestSignals(t *testing.T) {
	// It rises, falls and rises again.
	var close []float64
	for i := range 160 {
		close = append(close, 100+20*math.Sin(float64(i)/12))
	}
	high, low := slices.Clone(close), slices.Clone(close)
	for i := range close {
		high[i]++
		low[i]--
	}
	ts := series(t, map[string][]float64{"close": close, "high": high, "low": low, "volume": slices.Repeat([]float64{5}, 160)})
	if _, err := gotal.Signal(ts, gotal.With("period", 10)); err != nil {
		t.Fatal(err)
	}
	// The trends of this series are too short for the ADX.
	real := prices(t, 0)
	if _, err := gotal.Get("adxsignal")(real, gotal.With("period", 7)); err != nil {
		t.Fatal(err)
	}
	ts.Fields().Set("adxsignal", real.Fields().Get("adxsignal").Values())
	for _, name := range ts.Fields().Names() {
		v := ts.Fields().Get(name).Values()
		if !slices.Contains(v, 100) || !slices.Contains(v, -100) {
			t.Errorf("%s has no buy or no sell: %v", name, v)
		}
	}
	mom, sig := series(t, map[string][]float64{"close": {5, 4, 3, 4, 6, 5, 1}}), []float64{0, 0, 0, 0, 100, 0, -100}
	if _, err := gotal.Get("momsignal")(mom, gotal.With("period", 2)); err != nil {
		t.Fatal(err)
	}
	if got := mom.Fields().Get("momsignal").Values(); !slices.Equal(got, sig) {
		t.Errorf("momsignal is %v, want %v", got, sig)
	}
	rsi, below := series(t, map[string][]float64{"close": {5, 6, 5, 4, 3, 2, 3, 9, 20, 30}}), 0
	if _, err := gotal.Get("rsisignal")(rsi, gotal.With("period", 2)); err != nil {
		t.Fatal(err)
	}
	for i, v := range rsi.Fields().Get("rsisignal").Values() {
		if v == 100 {
			below = i // oversold while it falls
		}
	}
	for i, v := range rsi.Fields().Get("rsisignal").Values() {
		if v == 0 && math.Signbit(v) {
			t.Errorf("rsisignal is -0 at %d", i)
		}
	}
	if below == 0 || below > 5 {
		t.Errorf("rsisignal buys at %d, want it while the price falls", below)
	}
}

func TestProcessErrors(t *testing.T) {
	ind, err := gotal.New("rsi")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ind.Process(nil); err == nil {
		t.Error("a nil tick is accepted")
	}
	ticks := series(t, map[string][]float64{"close": {1, math.NaN()}}).Ticks()
	if _, err := ind.Process(ticks[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := ind.Process(ticks[1]); err == nil {
		t.Error("a tick without a close is accepted")
	}
}

// A long rise and a long fall are two states.
func TestHMM(t *testing.T) {
	close := []float64{100}
	for i := range 200 {
		r := 0.02 + 0.004*math.Sin(float64(i))
		if i >= 100 {
			r = -0.03 + 0.004*math.Cos(float64(i))
		}
		close = append(close, close[i]*math.Exp(r))
	}
	ts := series(t, map[string][]float64{"close": close})
	if _, err := gotal.Get("hmm")(ts); err != nil {
		t.Fatal(err)
	}
	v := ts.Fields().Get("hmm").Values()
	if !math.IsNaN(v[0]) || v[50] != 1 || v[150] != 0 {
		t.Errorf("hmm is %v, %v, %v, want NaN, 1, 0", v[0], v[50], v[150])
	}
}

func TestInfo(t *testing.T) {
	if !gotal.Has("cdldoji") || gotal.Has("nope") {
		t.Error("Has is wrong")
	}
	if got := gotal.Options("ema"); !slices.Equal(got, []string{"name", "source", "period", "alpha"}) {
		t.Errorf("the options of ema are %v", got)
	}
	if gotal.Options("nope") != nil {
		t.Error("an unknown id has options")
	}
}

// A series that is saved and read again has the old outputs as fields of its ticks.
func TestOutputWinsOverField(t *testing.T) {
	ts := series(t, map[string][]float64{"close": {1, 2, 3, 4}, "sma": {9, 9, 9, 9}})
	if _, err := gotal.Sma(ts, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := gotal.MOM(ts, gotal.With("source", "sma"), gotal.With("period", 1)); err != nil {
		t.Fatal(err)
	}
	if got, mom := ts.Column("sma"), ts.Fields().Get("mom").Last(); !slices.Equal(got, []float64{1, 2, 3, 4}) || mom != 1 {
		t.Errorf("sma is %v and its momentum %v", got, mom)
	}
	ind, _ := gotal.New("mom", gotal.With("source", "sma"), gotal.With("period", 1))
	sma, _ := gotal.New("sma", gotal.With("period", 1))
	var last gotal.Tick
	for _, tick := range ts.Ticks() {
		tick, _ = sma.Process(tick)
		last, _ = ind.Process(tick)
	}
	if v, _ := last.Signals("mom"); v["mom"] != 1 {
		t.Errorf("the momentum of the ticks is %v", v)
	}
}

func TestFisher(t *testing.T) {
	ts := prices(t, 0)
	if _, err := gotal.Get("fisher")(ts); err != nil {
		t.Fatal(err)
	}
	if v := ts.Fields().Get("fisher"); v.Max() > 3 || v.Min() < -3 {
		t.Errorf("fisher is %v to %v, it is at its limit", v.Min(), v.Max())
	}
	if _, err := gotal.Get("ifisher")(ts); err != nil {
		t.Fatal(err)
	}
	if v := ts.Fields().Get("ifisher").Values(); slices.ContainsFunc(v, math.IsNaN) {
		t.Error("ifisher has no value for high prices")
	}
}

func TestNewTickCopies(t *testing.T) {
	fields := map[string]float64{"close": 1}
	tick := gotal.NewTick(time.Unix(0, 0), fields)
	fields["close"] = 2
	if f, _ := tick.Fields(); f["close"] != 1 {
		t.Error("the tick changes with the map")
	}
}
