# gotal

[![Go Reference](https://pkg.go.dev/badge/github.com/rangertaha/gotal.svg)](https://pkg.go.dev/github.com/rangertaha/gotal)
[![Go version](https://img.shields.io/github/go-mod/go-version/rangertaha/gotal)](go.mod)
[![License](https://img.shields.io/github/license/rangertaha/gotal)](LICENSE)

A technical analysis library for Go, with 333 indicators for price history and live ticks.

* The functions and candlestick patterns of [TA-Lib](https://ta-lib.org), with the same values and without cgo
* Community indicators like SuperTrend, Ichimoku, Keltner channels and VWAP
* Buy and sell signals for RSI, MACD, stochastic and others
* On a whole series or one tick at a time
* CSV, JSON and JSON Lines files, and charts

The API can still change until there is a first release.

## Requirements

* [Go](https://go.dev/doc/install) 1.26 or later

## Installation

```sh
go get github.com/rangertaha/gotal
```

## Usage

Read prices from a file and add an indicator

```go
package main

import (
	"fmt"
	"log"

	"github.com/rangertaha/gotal"
	"github.com/rangertaha/gotal/io"
)

func main() {
	prices, err := io.Read("examples/prices.csv")
	if err != nil {
		log.Fatal(err)
	}
	if _, err := gotal.RSI(prices, gotal.With("period", 14)); err != nil {
		log.Fatal(err)
	}
	fmt.Println(prices.Fields().Get("rsi").Last())
}
```

An indicator adds its output to the series as a new field. One with more outputs adds more
fields, like `macd`, `macd_signal` and `macd_hist`. Bars before it has enough data are NaN.

Use prices you already have

```go
prices, err := ticker.New("btc", ticker.WithColumns(start, time.Hour, map[string][]float64{
	"high": high, "low": low, "close": close,
}))
```

Use an indicator by its id, all ids are in [docs/indicators.md](docs/indicators.md)

```go
gotal.Get("SUPERTREND")(prices, gotal.With("multiplier", 2))
```

Run a whole group. Indicators that need a field the prices don't have are left out

```go
gotal.Momentum(prices)
```

### Live ticks

`stream.Run` adds the values of an indicator to each tick as signals.

```go
live := stream.New("btc", ticks) // ticks is a <-chan gotal.Tick
out := stream.Run(live, "RSI", gotal.With("period", 14))
for tick := range out.Ticks() {
	if v, ok := tick.Signals("rsi"); ok {
		fmt.Println(tick.Time(), v["rsi"])
	}
}
if err := out.Err(); err != nil {
	log.Fatal(err)
}
```

`SMA` and `EMA` take the same time for every tick. The others keep all ticks and compute them
again for each new one, so they get slower on very long streams.

The values are the same as on a series, with a few exceptions. `FRACTAL` and the chikou line of
`ICHIMOKU` need later bars, so ticks don't get them. `GARCH`, `BSTS` and `HMM` are fitted to all
bars, so new bars change their older values.

The goroutine that sends to `ticks` has to stop by itself when the stream ends early.
`stream.Generate` takes a function that is told when to stop.

### Charts

```go
prices.Plot("close", "bbands_upper", "bbands_lower").Save("bbands.png", 10, 5)
```

There are more programs in [examples](examples), run them from the root of the repo with
`go run ./examples/batch`.

## Options

| Option | Description |
| --- | --- |
| `name` | Name of the output, the id in lower case by default |
| `source` | Field to read, `close` by default. It can be the output of another indicator |
| `period` | Number of bars |

`gotal.Options("MACD")` returns the options an indicator has. An option it doesn't have is an
error.

## Development

```sh
make check   # lint, tests with the race detector, coverage and known vulnerabilities
make docs    # write docs/indicators.md again
```

## Disclaimer

This is for education and research. It isn't financial advice, and there is no warranty.

## License

Copyright (C) 2026 Rangertaha

This program is free software: you can redistribute it and/or modify it under the terms of
the GNU General Public License as published by the Free Software Foundation, either version 3
of the License, or (at your option) any later version. See [LICENSE](LICENSE).
