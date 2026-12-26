// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package config

import (
	"testing"
	"time"

	"github.com/rangertaha/gotal/internal"
)

func TestConfig(t *testing.T) {
	now := time.Now()
	c, err := New(With("s", "x"), With("i", 3), With("f", 2.5), With("b", true), With("t", now), With("d", time.Hour), With("n", nil))
	if err != nil {
		t.Fatal(err)
	}
	if c.GetStr("s") != "x" || c.GetInt("i") != 3 || c.GetFloat("i") != 3 || c.GetFloat("f") != 2.5 || !c.GetBool("b") ||
		!c.GetTime("t").Equal(now) || c.GetDuration("d") != time.Hour || c.Get("i") != 3 {
		t.Error("a value is wrong")
	}
	if c.GetStr("i", "def") != "def" || c.GetInt("f", 7) != 7 || c.GetFloat("s", 1.5) != 1.5 || c.GetBool("x") || c.Get("x", 1) != 1 ||
		!c.GetTime("x", now).Equal(now) || c.GetDuration("x", 5) != 5 || c.GetSeries("x") != internal.TimeSeries(nil) {
		t.Error("a default is wrong")
	}
	if len(c.Keys()) != 7 || c.Keys()[0] != "b" {
		t.Errorf("the keys are %v", c.Keys())
	}
}

func TestNumber(t *testing.T) {
	for _, v := range []any{3, int8(3), int16(3), int32(3), int64(3), uint(3), uint8(3), uint16(3), uint32(3), uint64(3), float32(3), 3.0} {
		if f, ok := Number(v); !ok || f != 3 {
			t.Errorf("%T is %v, %v", v, f, ok)
		}
	}
	if _, ok := Number("3"); ok {
		t.Error("text is a number")
	}
}
