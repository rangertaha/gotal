// Copyright (C) 2026 Rangertaha <rangertaha@gmail.com>
// SPDX-License-Identifier: GPL-3.0-or-later

package gotal_test

import (
	"fmt"
	"log"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/rangertaha/gotal"
	"github.com/rangertaha/gotal/stream"
	"github.com/rangertaha/gotal/ticker"
)

func bars(n int) *ticker.Ticker {
	c := map[string][]float64{}
	for i := range n {
		x := 100 + 5*math.Sin(float64(i)/4)
		c["open"] = append(c["open"], x-0.5)
		c["high"] = append(c["high"], x+1)
		c["low"] = append(c["low"], x-1)
		c["close"] = append(c["close"], x)
		c["volume"] = append(c["volume"], 1000+x)
	}
	ts, err := ticker.New("prices", ticker.WithColumns(time.Unix(0, 0), time.Minute, c))
	if err != nil {
		log.Fatal(err)
	}
	return ts
}

// The functions with arguments have to call the indicator of the same name.
func TestFunctions(t *testing.T) {
	period := map[string]func(gotal.TimeSeries, int) (gotal.TimeSeries, error){
		"sma": gotal.Sma, "wma": gotal.Wma, "dema": gotal.Dema, "tema": gotal.Tema, "trima": gotal.Trima,
		"midpoint": gotal.Midpoint, "midprice": gotal.Midprice, "rsi": gotal.Rsi, "mom": gotal.Mom, "roc": gotal.Roc,
		"willr": gotal.Willr, "cci": gotal.Cci, "atr": gotal.Atr, "natr": gotal.Natr, "stddev": gotal.Stddev,
		"variance": gotal.Variance, "hma": gotal.Hma,
	}
	plain := map[string]func(gotal.TimeSeries) (gotal.TimeSeries, error){
		"trange": gotal.Trange, "obv": gotal.Obv, "ad": gotal.Ad, "avgprice": gotal.Avgprice, "medprice": gotal.Medprice,
		"typprice": gotal.Typprice, "wclprice": gotal.Wclprice, "vwap": gotal.Vwap, "hlc3": gotal.Hlc3, "ohlc4": gotal.Ohlc4,
		"heikinashi": gotal.Heikinashi,
	}
	for id, fn := range period {
		plain[id] = func(ts gotal.TimeSeries) (gotal.TimeSeries, error) { return fn(ts, 6) }
	}
	for id, fn := range plain {
		got, want := bars(60), bars(60)
		if _, err := fn(got); err != nil {
			t.Errorf("%s: %v", id, err)
			continue
		}
		var opts []gotal.ConfigOption
		if period[id] != nil {
			opts = append(opts, gotal.With("period", 6))
		}
		if _, err := gotal.Get(id)(want, opts...); err != nil {
			t.Errorf("%s: %v", id, err)
			continue
		}
		names := want.Fields().Names()
		if g := got.Fields().Names(); strings.Join(g, " ") != strings.Join(names, " ") {
			t.Errorf("%s has the fields %v, want %v", id, g, names)
			continue
		}
		for _, name := range names {
			if g, w := got.Fields().Get(name).Last(), want.Fields().Get(name).Last(); g != w {
				t.Errorf("%s is %v, want %v", name, g, w)
			}
		}
	}
}

func Example() {
	prices, err := ticker.New("prices", ticker.WithColumns(
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), 24*time.Hour,
		map[string][]float64{"close": {10, 11, 12, 11, 13}},
	))
	if err != nil {
		log.Fatal(err)
	}
	if _, err := gotal.SMA(prices, gotal.With("period", 3)); err != nil {
		log.Fatal(err)
	}
	prices.Print()
	// Output:
	// # prices (5 ticks)
	// time,close,sma
	// 2026-01-01T00:00:00Z,10,
	// 2026-01-02T00:00:00Z,11,
	// 2026-01-03T00:00:00Z,12,11
	// 2026-01-04T00:00:00Z,11,11.333333333333334
	// 2026-01-05T00:00:00Z,13,12
}

func Example_stream() {
	live := stream.Generate("live", func(emit func(gotal.Tick) bool) error {
		for i, price := range []float64{10, 11, 12, 11, 13} {
			if !emit(gotal.NewTick(time.Unix(int64(i), 0), map[string]float64{"close": price})) {
				break
			}
		}
		return nil
	})
	out := stream.Run(live, "SMA", gotal.With("period", 3))
	for tick := range out.Ticks() {
		if v, ok := tick.Signals("sma"); ok {
			fmt.Printf("%.2f\n", v["sma"])
		}
	}
	if err := out.Err(); err != nil {
		log.Fatal(err)
	}
	// Output:
	// 11.00
	// 11.33
	// 12.00
}

func ExampleOptions() {
	fmt.Println(gotal.Options("macd"))
	// Output: [name source fast_period slow_period signal_period]
}
