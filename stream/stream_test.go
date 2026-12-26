// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package stream_test

import (
	"errors"
	"math"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/rangertaha/gotal"
	"github.com/rangertaha/gotal/stream"
)

// count is a stream of closes 0, 1, 2 and so on. It ends after n ticks, or never
// when n is negative.
func count(n int, end error) *stream.Stream {
	return stream.Generate("count", func(emit func(gotal.Tick) bool) error {
		for i := 0; i != n; i++ {
			if !emit(gotal.NewTick(time.Unix(int64(i), 0), map[string]float64{"close": float64(i)})) {
				return nil
			}
		}
		return end
	})
}

// synctest fails when a goroutine is still there at the end of a test.
func TestApply(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		broken := errors.New("broken")
		s := stream.Run(stream.Sma(stream.Ema(count(10, broken), 3, 0), 2), "rsi", gotal.With("period", 4))
		n := 0
		for tick := range s.Ticks() {
			if v, ok := tick.Signals("ema"); ok != (n >= 2) || ok && v["ema"] != float64(n-1) {
				t.Errorf("ema is %v for tick %d", v, n)
			}
			if v, ok := tick.Signals("sma"); ok != (n >= 1) || ok && v["sma"] != float64(n)-0.5 {
				t.Errorf("sma is %v for tick %d", v, n)
			}
			if _, ok := tick.Signals("rsi"); ok != (n >= 4) {
				t.Errorf("rsi is there for tick %d", n)
			}
			n++
		}
		if s.Ready() {
			t.Error("the stream is ready after its end")
		}
		if n != 10 || !errors.Is(s.Err(), broken) || s.Name() != "count" {
			t.Errorf("%d ticks, error %v, name %q", n, s.Err(), s.Name())
		}
		if err := <-s.Errors(); !errors.Is(err, broken) {
			t.Errorf("the error is %v", err)
		}
		if _, open := <-s.Errors(); open {
			t.Error("Errors is still open")
		}
	})
}

func TestClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := stream.Sma(stream.Ema(count(-1, nil), 3, 0), 2)
		<-s.Ticks()
		if !s.Ready() {
			t.Error("the stream isn't ready")
		}
		s.Close()
		s.Close()
		for range s.Ticks() {
		}
		if s.Ready() || s.Err() != nil {
			t.Errorf("ready is %v, error %v", s.Ready(), s.Err())
		}
	})
}

func TestBadOptions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, s := range []*stream.Stream{
			stream.Sma(count(-1, nil), 0),
			stream.Run(count(-1, nil), "nope"),
			stream.SMA(count(-1, nil), gotal.With("source", "nope")),
		} {
			n := 0
			for range s.Ticks() {
				if n++; n == 5 {
					s.Close()
				}
			}
			if s.Err() == nil && n < 5 {
				t.Error("there is no error")
			}
		}
	})
}

func TestMissingField(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		in := stream.Generate("x", func(emit func(gotal.Tick) bool) error {
			emit(gotal.NewTick(time.Unix(0, 0), map[string]float64{"close": 1}))
			emit(gotal.NewTick(time.Unix(1, 0), map[string]float64{"close": math.NaN()}))
			emit(gotal.NewTick(time.Unix(2, 0), map[string]float64{"close": 1}))
			return nil
		})
		s := stream.Sma(in, 1)
		n := 0
		for range s.Ticks() {
			n++
		}
		if err := s.Err(); n != 1 || err == nil || !strings.Contains(err.Error(), "close") {
			t.Errorf("%d ticks, error %v", n, err)
		}
	})
}

func TestNew(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ticks, errs := make(chan gotal.Tick), make(chan error, 30)
		for range 30 { // more than fit, nobody reads them
			errs <- errors.New("late")
		}
		close(errs)
		s := stream.New("mine", ticks, errs)
		go func() {
			ticks <- gotal.NewTick(time.Unix(0, 0), nil)
			close(ticks)
		}()
		s.Print()
		if s.Err() == nil {
			t.Error("the error is lost")
		}
		done := make(chan gotal.Tick)
		close(done)
		for range stream.New("empty", done).Ticks() {
			t.Error("there is a tick")
		}
	})
}
