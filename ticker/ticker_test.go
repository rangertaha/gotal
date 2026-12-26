// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package ticker_test

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/rangertaha/gotal"
	"github.com/rangertaha/gotal/ticker"
	"gonum.org/v1/gonum/stat"
)

var start = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func closes(t *testing.T, x ...float64) *ticker.Ticker {
	t.Helper()
	ts, err := ticker.New("test", ticker.WithTags(map[string]string{"symbol": "X"}),
		ticker.WithColumns(start, time.Hour, map[string][]float64{"close": x}))
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

func TestAdd(t *testing.T) {
	ts := closes(t, 1, 2)
	if _, err := gotal.Sma(ts, 1); err != nil {
		t.Fatal(err)
	}
	// Sub-second times stay in order, and the computed field is dropped.
	a := gotal.NewTick(start.Add(-time.Millisecond), map[string]float64{"close": 9})
	b := gotal.NewTick(start.Add(-2*time.Millisecond), map[string]float64{"close": 8})
	if err := ts.Add(a, b); err != nil {
		t.Fatal(err)
	}
	if got := ts.Column("close"); !slices.Equal(got, []float64{8, 9, 1, 2}) {
		t.Errorf("close is %v", got)
	}
	if ts.Fields().Len() != 0 {
		t.Error("the field is still there, without a value for the new ticks")
	}
	if ts.Add(nil) == nil {
		t.Error("a nil tick is accepted")
	}
	if ts.First() != b || ts.At(1) != a || ts.At(-1) != nil || ts.At(4) != nil || ts.Last() == nil {
		t.Error("First, At or Last is wrong")
	}
	if ts.Len() != 4 || ts.IsEmpty() {
		t.Error("Len or IsEmpty is wrong")
	}
}

func TestNewErrors(t *testing.T) {
	if _, err := ticker.New("x", ticker.WithColumns(start, 1, map[string][]float64{"a": {1}, "b": {1, 2}})); err == nil {
		t.Error("columns with different lengths are accepted")
	}
	if _, err := ticker.New("x", ticker.WithTicks(nil)); err == nil {
		t.Error("a nil tick is accepted")
	}
	ts, err := ticker.New("x", ticker.WithName("y"))
	if err != nil || ts.Name() != "y" || ts.First() != nil || ts.Last() != nil {
		t.Errorf("the empty series is %v, %v", ts, err)
	}
}

func TestFields(t *testing.T) {
	ts := closes(t, 1, 2)
	f := ts.Fields()
	f.Set("b", []float64{1, 2})
	f.Set("a", []float64{3, 4})
	if f.Get("nope") != nil {
		t.Error("a missing field isn't nil")
	}
	if got := ts.Fields("a", "nope").Names(); !slices.Equal(got, []string{"a"}) {
		t.Errorf("the filtered names are %v", got)
	}
	if got := f.Names(); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("the names are %v", got)
	}
	f.Delete("a")
	if f.Len() != 1 || ts.Column("a") != nil {
		t.Error("the field isn't deleted")
	}
	tags := ts.Tags()
	tags.Set("market", "Y")
	if !slices.Equal(tags.Values(), []string{"Y", "X"}) || tags.Get("symbol") != "X" {
		t.Errorf("the tags are %v", tags)
	}
	if got := ts.Tags("market", "nope"); got.Len() != 1 {
		t.Errorf("the filtered tags are %v", got)
	}
	tags.Delete("market")
	if tags.Len() != 1 {
		t.Error("the tag isn't deleted")
	}
}

func TestRange(t *testing.T) {
	ts := closes(t, 1, 2, 3, 4)
	ts.Fields().Set("x", []float64{5, 6, 7, 8})
	got, err := ts.Range(1, 3)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.Column("close"), []float64{2, 3}) || !slices.Equal(got.Column("x"), []float64{6, 7}) || got.Tags().Get("symbol") != "X" {
		t.Errorf("the range is %v %v", got.Column("close"), got.Column("x"))
	}
	for _, r := range [][2]int{{-1, 2}, {0, 5}, {3, 2}} {
		if _, err := ts.Range(r[0], r[1]); err == nil {
			t.Errorf("range %v is accepted", r)
		}
	}
}

func TestSave(t *testing.T) {
	ts := closes(t, 1.5, 2, 3)
	if err := ts.Add(gotal.NewTick(start.Add(3*time.Hour), map[string]float64{"volume": 7})); err != nil {
		t.Fatal(err)
	}
	ts.Fields().Set("sma", []float64{math.NaN(), 1.75, 2.5})
	want := "time,close,volume,sma\n2026-01-01T00:00:00Z,1.5,,\n2026-01-01T01:00:00Z,2,,1.75\n" +
		"2026-01-01T02:00:00Z,3,,2.5\n2026-01-01T03:00:00Z,,7,\n"
	path := filepath.Join(t.TempDir(), "x.csv")
	if err := ts.Save(path); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(path); string(got) != want {
		t.Errorf("the file is\n%s", got)
	}
	if ts.Save(filepath.Join(path, "x.csv")) == nil {
		t.Error("a path that can't be written is accepted")
	}
	if ts.Save("/dev/full") == nil {
		if _, err := os.Stat("/dev/full"); err == nil {
			t.Error("a full disk isn't an error")
		}
	}
	ts.Print()
}

func TestVector(t *testing.T) {
	ts := closes(t, 1)
	nan := math.NaN()
	ts.Fields().Set("x", []float64{nan, 4, -1, 3})
	v := ts.Fields().Get("x")
	for name, tt := range map[string][2]float64{
		"sum": {v.Sum(), 6}, "min": {v.Min(), -1}, "max": {v.Max(), 4}, "range": {v.Range(), 5},
		"mean": {v.Mean(), 2}, "last": {v.Last(), 3}, "norm": {v.Norm(1), 8}, "variance": {v.Variance(), 7},
		"stddev": {v.StdDev(), math.Sqrt(7)}, "median": {v.Quantile(0.5, stat.Empirical, nil), 3},
		"weighted": {v.Quantile(0.5, stat.Empirical, []float64{1, 1, 9, 1}), -1},
	} {
		if math.Abs(tt[0]-tt[1]) > 1e-12 {
			t.Errorf("%s is %v, want %v", name, tt[0], tt[1])
		}
	}
	ts.Fields().Set("empty", nil)
	e := ts.Fields().Get("empty")
	for i, f := range []float64{v.First(), e.First(), e.Last(), e.Sum(), e.Min(), e.Max(), e.Range(), e.Mean(), e.Norm(2), e.StdDev(), e.Quantile(0.5, stat.Empirical, nil)} {
		if !math.IsNaN(f) {
			t.Errorf("%d is %v, want NaN", i, f)
		}
	}
}

func TestPlot(t *testing.T) {
	ts := closes(t, 1, 2, 3, 2)
	ts.Fields().Set("sma", []float64{math.NaN(), 1.5, 2.5, 2.5})
	path := filepath.Join(t.TempDir(), "x.png")
	if err := ts.Plot().Save(path, 4, 3); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); !bytes.HasPrefix(b, []byte("\x89PNG")) {
		t.Error("it isn't a PNG file")
	}
	if err := ts.Plot("close", "sma").Save(path, 4, 3); err != nil {
		t.Error(err)
	}
	if ts.Plot("nope").Save(path, 4, 3) == nil || ts.Plot("nope").Show(4, 3) == nil {
		t.Error("a missing field is drawn")
	}
	if closes(t, 1).Plot().Save(path, 4, 3) == nil {
		t.Error("a chart without fields is drawn")
	}
}
