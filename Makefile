.PHONY: run bench regen clean test help

# Default target
help:
	@echo "Available targets:"
	@echo "  run    - Start the HTTP server"
	@echo "  bench  - Run benchmarks with memory stats"
	@echo "  regen  - Regenerate templates from scratch"
	@echo "  clean  - Remove generated templates"
	@echo "  test   - Run tests"
	@echo "  help   - Show this help message"

run:
	go run ./cmd/server

bench:
	go test -bench . -benchmem ./internal/bench/

regen:
	rm -rf templates
	go run ./cmd/server

clean:
	rm -rf templates

test:
	go test ./...

# More specific benchmark commands
bench-all:
	go test -bench BenchmarkParseAll -benchmem ./internal/bench/

bench-prelisted:
	go test -bench BenchmarkParsePrelisted -benchmem ./internal/bench/

bench-bundle:
	go test -bench BenchmarkParseBundle -benchmem ./internal/bench/

bench-preload-map:
	go test -bench BenchmarkPreloadMap -benchmem ./internal/bench/

bench-preload-big:
	go test -bench BenchmarkPreloadBig -benchmem ./internal/bench/

bench-compare:
	go test -bench . -benchmem ./internal/bench/ | sort -k3 -n

# Development targets
dev-deps:
	go mod tidy
	go mod verify

fmt:
	go fmt ./...

vet:
	go vet ./...
