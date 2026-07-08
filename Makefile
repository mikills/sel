GOLINES := go run github.com/segmentio/golines@v0.13.0
MAXLEN  := 120
FUZZTIME ?= 120s

.DEFAULT_GOAL := help

.PHONY: help fmt fmt-check vet test race audit check fuzz

help: ## List available targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{printf "  %-12s %s\n", $$1, $$2}'

fmt: ## Format all Go files (gofmt + golines, wrap at 120 cols)
	gofmt -w .
	$(GOLINES) --max-len=$(MAXLEN) -w .

fmt-check: ## Fail if any file is not gofmt-clean
	@unformatted=$$(gofmt -l .); \
	if [ -n "$$unformatted" ]; then \
		echo "gofmt: files need formatting:"; echo "$$unformatted"; exit 1; \
	fi

vet: ## Run go vet
	go vet ./...

test: ## Run the unit test suite
	go test ./...

race: ## Run tests under the race detector
	go test -race ./...

audit: ## Run the diago static-analysis gate
	diago -target ./... -race -coverage -deps -u1000 -modernize -output /tmp/sel-diago.txt -summary-limit 100

check: fmt-check vet test race audit ## Full per-change validation bar

fuzz: ## Active fuzzing (release gate; override FUZZTIME to change duration)
	go test -fuzz=FuzzLexerParser -fuzztime=$(FUZZTIME) -run='^$$' .
	go test -fuzz=FuzzEvaluateDeterministic -fuzztime=$(FUZZTIME) -run='^$$' ./finance/
