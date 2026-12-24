# WSL: se /tmp estiver cheio, o Go usa .gocache como TMPDIR.
export GOCACHE := $(CURDIR)/.gocache
export TMPDIR := $(GOCACHE)
export CGO_ENABLED ?= 0

.PHONY: build test run-smoke

build:
	@mkdir -p bin $(GOCACHE)
	go build -o bin/solpraia-load ./cmd/solpraia-load

test:
	go test ./... -count=1

run-smoke: build
	./bin/solpraia-load --vus 1 --duration 5s

run-guest: build
	./bin/solpraia-load --scenario journey_guest --vus 1 --duration 30s