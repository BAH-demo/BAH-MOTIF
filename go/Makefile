.PHONY: all build test vet fmt clean

GO := go
MODULE := github.com/BAH-demo/BAH-MOTIF/go

all: fmt vet test build

build:
	$(GO) build ./cmd/lgbm
	$(GO) build ./cmd/malconv
	$(GO) build ./cmd/outliers

test:
	$(GO) test ./pkg/... -v -count=1

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

clean:
	$(GO) clean
	rm -f lgbm malconv outliers

install:
	$(GO) install ./cmd/lgbm
	$(GO) install ./cmd/malconv
	$(GO) install ./cmd/outliers

lint:
	@which golangci-lint > /dev/null 2>&1 || echo "golangci-lint not installed, skipping"
	@which golangci-lint > /dev/null 2>&1 && golangci-lint run ./... || true

bench:
	$(GO) test ./pkg/... -bench=. -benchmem

cover:
	$(GO) test ./pkg/... -coverprofile=coverage.out
	$(GO) tool cover -html=coverage.out -o coverage.html

help:
	@echo "Available targets:"
	@echo "  all      - Format, vet, test, and build"
	@echo "  build    - Build all CLI binaries"
	@echo "  test     - Run all unit tests"
	@echo "  vet      - Run go vet"
	@echo "  fmt      - Format all Go files"
	@echo "  clean    - Remove built binaries"
	@echo "  install  - Install CLI binaries"
	@echo "  lint     - Run golangci-lint (if installed)"
	@echo "  bench    - Run benchmarks"
	@echo "  cover    - Generate coverage report"
	@echo "  help     - Show this help message"
