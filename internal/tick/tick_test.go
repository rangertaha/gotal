// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package tick

import (
	"testing"
	"time"
)

func TestTick(t *testing.T) {
	at := time.Date(2026, 1, 1, 10, 30, 0, 5, time.UTC)
	fields := map[string]float64{"close": 1}
	a := NewTick(at, 0, fields, nil, map[string]string{"symbol": "X"})
	if !a.Time().Equal(at) {
		t.Errorf("the time is %v, want %v", a.Time(), at)
	}
	if got := NewTick(at, time.Hour, nil, nil, nil).Time(); got.Minute() != 0 || got.Hour() != 10 {
		t.Errorf("the start of the hour is %v", got)
	}
	b := WithSignals(WithSignals(a, map[string]float64{"x": 1, "y": 1}), map[string]float64{"x": 2})
	if s, ok := b.Signals("x", "y"); !ok || s["x"] != 2 || s["y"] != 1 {
		t.Errorf("the signals are %v", s)
	}
	if s, _ := a.Signals(); len(s) != 0 {
		t.Error("the first tick is changed")
	}
	fields["close"] = 5
	if f, _ := b.Fields("close"); f["close"] != 1 {
		t.Error("the copy shares its fields")
	}
	if tags, ok := b.Tags("symbol"); !ok || tags["symbol"] != "X" {
		t.Errorf("the tags are %v", tags)
	}
	if _, ok := b.Fields("nope"); ok {
		t.Error("a missing field is found")
	}
	if WithSignals(nil, nil) != nil {
		t.Error("nil isn't nil")
	}
}
