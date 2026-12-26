# Contributing

Bug reports and pull requests are welcome.

## Development

You need Go 1.26 or later, plus [golangci-lint](https://golangci-lint.run/) for the lint
check. CI is started by hand, so run the checks before opening a pull request:

```sh
make check
```

## Adding an indicator

1. Add the math to `internal/talib`, as a function of slices. Bars before there is enough data are NaN.
2. Add it to the file of its group in `internal/indicators`, with its input and options.
3. Run `make docs`, and `go test ./internal/indicators -run LastValues -update` when TA-Lib doesn't have it.

When TA-Lib has it, `make known` adds the values it has to match.

## Pull requests

Keep a pull request to one change, add a test for any bug it fixes, and add a
line under `## [Unreleased]` in `CHANGELOG.md` for anything a user would notice.
