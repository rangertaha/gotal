// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package indicators_test

import (
	"encoding/json"
	"flag"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rangertaha/gotal"
	"github.com/rangertaha/gotal/internal/indicators"
	gio "github.com/rangertaha/gotal/io"
	"github.com/rangertaha/gotal/ticker"
)

var update = flag.Bool("update", false, "write testdata/gotal.json again")

func load(t *testing.T, file string, to any) {
	t.Helper()
	b, err := os.ReadFile("testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, to); err != nil {
		t.Fatal(err)
	}
}

// prices returns the first n bars of examples/prices.csv, or all when n is 0, with all
// fields that indicators read by default.
func prices(t *testing.T, n int) *ticker.Ticker {
	t.Helper()
	ts, err := gio.Read("../../examples/prices.csv")
	if err != nil {
		t.Fatal(err)
	}
	if n == 0 {
		n = ts.Len()
	}
	columns := map[string][]float64{}
	for _, name := range []string{"open", "high", "low", "close", "volume"} {
		columns[name] = ts.Column(name)[:n]
	}
	columns["periods"], columns["benchmark"] = make([]float64, n), make([]float64, n)
	for i := range n {
		columns["periods"][i] = float64(5 + i%10)
		columns["benchmark"][i] = 300 + 20*math.Sin(float64(i)/9)
	}
	return series(t, columns)
}

func series(t *testing.T, columns map[string][]float64) *ticker.Ticker {
	t.Helper()
	ts, err := ticker.New("prices", ticker.WithColumns(time.Unix(0, 0), time.Minute, columns))
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

func field(name, key string) string {
	if key == "" {
		return name
	}
	return name + "_" + key
}

// The values are written by testdata/known_values.py.
func TestValuesMatchTALib(t *testing.T) {
	var known struct {
		Indicators map[string]struct {
			Args   map[string]any
			Series map[string]struct {
				First int
				At    map[string]float64
			}
		}
	}
	load(t, "talib.json", &known)
	if len(known.Indicators) < 160 {
		t.Fatalf("talib.json has %d indicators", len(known.Indicators))
	}
	for id, want := range known.Indicators {
		t.Run(id, func(t *testing.T) {
			ts := prices(t, 0)
			opts := []gotal.ConfigOption{gotal.With("name", "x")}
			for k, v := range want.Args {
				opts = append(opts, gotal.With(k, v))
			}
			if id == "acos" || id == "asin" { // only defined up to 1
				x := ts.Column("close")
				for i := range x {
					x[i] /= 1000
				}
				ts.Fields().Set("small", x)
				opts = append(opts, gotal.With("source", "small"))
			}
			if id == "beta" || id == "correl" {
				opts = append(opts, gotal.With("source1", "high"), gotal.With("source2", "low"))
			}
			if _, err := gotal.Get(id)(ts, opts...); err != nil {
				t.Fatal(err)
			}
			for key, w := range want.Series {
				v := ts.Fields().Get(field("x", key))
				if v == nil {
					t.Fatalf("there is no %q, only %v", field("x", key), ts.Fields().Names())
				}
				got := v.Values()
				if first := slices.IndexFunc(got, func(v float64) bool { return !math.IsNaN(v) }); first < 0 || first > w.First {
					t.Errorf("%q starts at %d, want %d or before", key, first, w.First)
				}
				for at, v := range w.At {
					i, _ := strconv.Atoi(at)
					if !(math.Abs(got[i]-v) <= 1e-6*max(1, math.Abs(v))) {
						t.Errorf("%q is %v at %d, want %v", key, got[i], i, v)
					}
				}
			}
		})
	}
}

func TestPatternsMatchTALib(t *testing.T) {
	var known struct {
		Open, High, Low, Close []float64
		Signals                map[string]map[string]float64
	}
	load(t, "candles.json", &known)
	ts := series(t, map[string][]float64{"open": known.Open, "high": known.High, "low": known.Low, "close": known.Close})
	if _, err := gotal.Pattern(ts); err != nil {
		t.Fatal(err)
	}
	for _, id := range gotal.Group("pattern") {
		want, ok := known.Signals[id]
		if !ok {
			t.Errorf("%s isn't in candles.json", id)
		}
		wrong := 0
		for i, v := range ts.Fields().Get(id).Values() {
			if v != want[strconv.Itoa(i)] {
				wrong++
			}
		}
		if wrong > 0 {
			t.Errorf("%s has %d wrong bars", id, wrong)
		}
	}
}

// testdata/gotal.json has the last value of all indicators that TA-Lib doesn't
// have. Write it again with: go test ./internal/indicators -run LastValues -update
func TestLastValues(t *testing.T) {
	var talib struct{ Indicators map[string]any }
	load(t, "talib.json", &talib)
	got := map[string]map[string]*float64{}
	for _, id := range gotal.List() {
		if _, ok := talib.Indicators[id]; ok {
			continue
		}
		ts := prices(t, 0)
		if _, err := gotal.Get(id)(ts, gotal.With("name", "x")); err != nil {
			t.Errorf("%s: %v", id, err)
			continue
		}
		got[id] = map[string]*float64{}
		for _, name := range ts.Fields().Names() {
			if v := ts.Fields().Get(name).Last(); !math.IsNaN(v) {
				got[id][name] = &v
			} else {
				got[id][name] = nil
			}
		}
	}
	if *update {
		b, _ := json.MarshalIndent(got, "", " ")
		if err := os.WriteFile("testdata/gotal.json", append(b, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want := map[string]map[string]*float64{}
	load(t, "gotal.json", &want)
	if len(got) != len(want) {
		t.Errorf("there are %d indicators, want %d", len(got), len(want))
	}
	for id := range want {
		for name, w := range want[id] {
			g, ok := got[id][name]
			if !ok || (g == nil) != (w == nil) || g != nil && math.Abs(*g-*w) > 1e-6*max(1, math.Abs(*w)) {
				t.Errorf("%s: %s is wrong", id, name)
			}
		}
	}
}

// No indicator may panic or return something else than one value for each bar,
// whatever the length of the series and the arguments are.
func TestEveryIndicatorRuns(t *testing.T) {
	for _, id := range gotal.List() {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			d, _ := indicators.Lookup(id)
			if d.Doc == "" || !slices.Contains(gotal.Groups(), string(d.Group)) {
				t.Error("it has no description or group")
			}
			numbers := [][]any{{nil}, {1, 0.0}, {2, 1.0}, {40, -3.0}, {5000, 1e9}}
			for _, n := range []int{0, 1, 3, 90} {
				ts := prices(t, max(n, 1))
				if n == 0 {
					ts = series(t, nil)
				}
				for _, set := range numbers {
					opts := []gotal.ConfigOption{gotal.With("name", "x")}
					for _, p := range d.Params {
						if strings.HasSuffix(p.Name, "_iter") || set[0] == nil {
							continue
						}
						switch p.Default.(type) {
						case int:
							opts = append(opts, gotal.With(p.Name, set[0]))
						case float64:
							if id != "ema" {
								opts = append(opts, gotal.With(p.Name, set[1]))
							}
						}
					}
					if _, err := gotal.Get(id)(ts, opts...); err != nil {
						t.Fatalf("%d bars, arguments %v: %v", n, set, err)
					}
					for _, name := range ts.Fields().Names() {
						v := ts.Fields().Get(name).Values()
						if len(v) != ts.Len() {
							t.Fatalf("%s has %d values for %d bars", name, len(v), ts.Len())
						}
						if slices.ContainsFunc(v, func(f float64) bool { return math.IsInf(f, 0) }) {
							t.Fatalf("%s is infinite", name)
						}
					}
				}
			}
		})
	}
}

// Prices that don't move divide by zero in many indicators.
func TestFlatPrices(t *testing.T) {
	flat := map[string][]float64{}
	for _, name := range []string{"open", "high", "low", "close", "volume", "periods", "benchmark"} {
		flat[name] = slices.Repeat([]float64{10}, 200)
	}
	ts, err := gotal.RunAll(series(t, flat))
	if err != nil {
		t.Fatal(err)
	}
	if n := ts.Fields().Len(); n < 330 {
		t.Errorf("there are %d fields", n)
	}
	if v := ts.Fields().Get("sma").Last(); v != 10 {
		t.Errorf("sma is %v, want 10", v)
	}
}

// wholeSeries are the indicators whose value of a bar uses bars after it.
var wholeSeries = []string{"bsts", "garch", "hmm", "fractal", "ichimoku"}

func TestTicksMatchSeries(t *testing.T) {
	const n = 130
	for _, id := range gotal.List() {
		if slices.Contains(wholeSeries, id) {
			continue
		}
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			ts := prices(t, n)
			if _, err := gotal.Get(id)(ts); err != nil {
				t.Fatal(err)
			}
			ind, err := gotal.New(id)
			if err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if ind.Ready() {
					t.Fatal("it is ready without a tick")
				}
				for i, in := range ts.Ticks() {
					out, err := ind.Process(in)
					if err != nil {
						t.Fatal(err)
					}
					signals, _ := out.Signals()
					for _, name := range ts.Fields().Names() {
						want := ts.Fields().Get(name).Values()[i]
						got, ok := signals[name]
						if ok == math.IsNaN(want) || ok && math.Abs(got-want) > 1e-9*max(1, math.Abs(want)) {
							t.Fatalf("%s is %v, %v for tick %d, want %v", name, got, ok, i, want)
						}
					}
				}
				if err := ind.Reset(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}
