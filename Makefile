COVERMIN := 90

.PHONY: help test race cover lint vuln docs known check

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-8s\033[0m %s\n", $$1, $$2}'

test: ## Run the tests
	go test ./...

race: ## Run the tests with the race detector
	go test -race ./...

# The profile has each block once per test binary, a block counts when any of
# them ran it. Cached results can have the blocks of older code, so -count=1.
cover: ## Run the tests with coverage and fail under COVERMIN percent
	go test -count=1 -coverpkg=.,./internal/...,./io,./stream,./ticker -coverprofile=cover.out ./...
	@awk -v min=$(COVERMIN) 'NR > 1 { n[$$1] = $$2; if ($$3 > 0) hit[$$1] = 1 } \
		END { for (b in n) { t += n[b]; if (b in hit) c += n[b] }; p = 100 * c / t; \
		printf "coverage: %.1f%%\n", p; if (p < min) { print "coverage is under " min "%"; exit 1 } }' cover.out

lint: ## Run gofmt, go vet and golangci-lint
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)
	go vet ./...
	golangci-lint run ./...

vuln: ## Check dependencies for known vulnerabilities
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

docs: ## Write docs/indicators.md
	go test ./internal/indicators -run TestDocs -update

known: ## Write the values of TA-Lib that the tests expect (needs pip install TA-Lib)
	python3 internal/indicators/testdata/known_values.py

check: lint race cover vuln ## Run everything CI runs
