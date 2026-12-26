# Changelog

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this
project follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

First version as a library. The trading framework that was on `main` didn't build and is gone.

### Added

- 333 indicators. The ones TA-Lib has, with all 61 candlestick patterns, are tested against its values.
- Buy and sell signals, like `RSISIGNAL` and `MACDSIGNAL_CROSS`
- Functions that run a whole group, like `gotal.Momentum`, and `gotal.RunAll`
- `gotal.New` and `stream.Run` for every indicator on live ticks
- `gotal.NewTick` and `ticker.WithColumns` to use prices from anywhere
- Readers for CSV, JSON and JSON Lines files
- Line charts with `Plot`
- The output of an indicator can be the input of another, with the `source` option

### Removed

- The `gota` command, which only printed messages
- The copy of the `dag` package of HashiCorp Terraform. Its license, BUSL-1.1, doesn't go with the GPL.
