# Go Template Cache Benchmark

A reproducible benchmark project that measures the performance difference between various HTML template parsing strategies for Go web servers.

## What This Project Measures

This project isolates and measures the cost of template parsing by comparing five different rendering strategies:

1. **parse-all** - Discovers and parses all template files on every HTTP request
2. **parse-prelisted** - Uses a precomputed list of template files, but parses them on every request
3. **parse-bundle** - Parses only the files needed for one page bundle (layout + partials + page)
4. **preload-map** - Preloads page-specific template bundles into memory at startup
5. **preload-big** - Parses everything once into one large template set at startup

The goal is to understand the performance trade-offs between parsing overhead and memory usage.

## Project Structure

```
go-template-cache-bench/
├── cmd/server/                    # HTTP server implementation
│   └── main.go
├── internal/
│   ├── generator/                 # Template generation logic
│   │   └── generator.go
│   ├── render/                    # Rendering strategies
│   │   ├── common.go             # Shared utilities
│   │   ├── parse_all.go          # Parse all files per request
│   │   ├── parse_prelisted.go    # Parse prelisted files per request
│   │   ├── parse_bundle.go       # Parse page bundle per request
│   │   ├── preload_map.go        # Preload page-specific bundles
│   │   └── preload_big.go        # Preload everything into one set
│   └── bench/                    # Benchmarks
│       └── bench_test.go
├── templates/                    # Generated templates (256 files)
├── Makefile                      # Build and run commands
├── README.md                     # This file
└── go.mod                        # Go module definition
```

## Template Generation

The project automatically generates a realistic template tree with exactly **256 HTML files** totaling approximately **1.83 MiB**:

- **templates/layouts/** - 8 layout files (base, admin, minimal, etc.)
- **templates/partials/** - 48 partial files (headers, footers, sidebars, cards, etc.)
- **templates/pages/** - 100 page files (dashboard, profile, settings, etc.)
- **templates/nested/a/** - 50 nested files
- **templates/nested/b/** - 50 nested files

Each template includes:
- Valid `html/template` syntax with `{{define}}`, `{{template}}`, `{{range}}`, `{{if}}`
- Realistic Go template constructs and field interpolation
- Deterministic lorem ipsum content for consistent sizing
- Shared partials and nested template relationships

The generator uses a fixed seed (42) to ensure deterministic output across runs.

## How to Run the Server

### Start the Server

```bash
# Using make
make run

# Or directly
go run ./cmd/server
```

The server will:
1. Automatically generate templates if they don't exist
2. Initialize preload strategies
3. Start on `:8080`

### Available Routes

- `GET /healthz` - Health check
- `GET /parse-all/{page}` - Parse-all strategy
- `GET /parse-prelisted/{page}` - Parse-prelisted strategy  
- `GET /parse-bundle/{page}` - Parse-bundle strategy
- `GET /preload-map/{page}` - Preload-map strategy
- `GET /preload-big/{page}` - Preload-big strategy

### Example Pages

Try these page names:
- `dashboard`
- `profile` 
- `settings`
- `workitems`
- `projects`
- `reports`
- `analytics`
- `users`

### Example curl Commands

```bash
# Health check
curl http://localhost:8080/healthz

# Test different rendering strategies
curl http://localhost:8080/parse-all/dashboard
curl http://localhost:8080/parse-prelisted/dashboard
curl http://localhost:8080/parse-bundle/dashboard
curl http://localhost:8080/preload-map/dashboard
curl http://localhost:8080/preload-big/dashboard

# Test different pages
curl http://localhost:8080/preload-map/profile
curl http://localhost:8080/preload-map/settings
```

## How to Run Benchmarks

### Run All Benchmarks

```bash
# Using make
make bench

# Or directly
go test -bench . -benchmem ./internal/bench/
```

### Run Specific Benchmarks

```bash
# Individual strategies
make bench-all
make bench-prelisted
make bench-bundle
make bench-preload-map
make bench-preload-big

# Compare all strategies (sorted by performance)
make bench-compare
```

### Example Benchmark Commands

```bash
# Run all benchmarks with memory stats
go test -bench . -benchmem ./internal/bench/

# Run only parse-all benchmark
go test -bench BenchmarkParseAll -benchmem ./internal/bench/

# Run benchmarks with different pages
go test -bench BenchmarkParseAll_DifferentPages -benchmem ./internal/bench/

# Run with higher iteration count
go test -bench . -benchmem -count 5 ./internal/bench/
```

## Rendering Strategy Details

### parse-all
- **Discovery**: Walks templates directory on every request
- **Parsing**: Parses all 256 files on every request
- **Memory**: Lowest memory usage (no caching)
- **Performance**: Highest CPU usage (slowest)

### parse-prelisted  
- **Discovery**: File list computed once at startup
- **Parsing**: Parses all 256 files on every request
- **Memory**: Low memory usage (file list only)
- **Performance**: High CPU usage (slightly faster than parse-all)

### parse-bundle
- **Discovery**: Computes minimal file set per page
- **Parsing**: Parses ~6-8 files per request (layout + partials + page)
- **Memory**: Low memory usage (no caching)
- **Performance**: Medium CPU usage (faster than full parsing)

### preload-map
- **Discovery**: Page bundles computed at startup
- **Parsing**: Parses each page bundle once, caches in memory
- **Memory**: Medium memory usage (cached templates per page)
- **Performance**: Low CPU usage (fast execution only)

### preload-big
- **Discovery**: All files discovered at startup
- **Parsing**: Parses everything once into one template set
- **Memory**: High memory usage (one large template set)
- **Performance**: Lowest CPU usage (fastest execution)

## Makefile Targets

- `make run` - Start the HTTP server
- `make bench` - Run all benchmarks with memory stats
- `make regen` - Regenerate templates from scratch
- `make clean` - Remove generated templates
- `make test` - Run all tests
- `make help` - Show available targets

### Specific Benchmark Targets

- `make bench-all` - Parse-all benchmarks only
- `make bench-prelisted` - Parse-prelisted benchmarks only
- `make bench-bundle` - Parse-bundle benchmarks only
- `make bench-preload-map` - Preload-map benchmarks only
- `make bench-preload-big` - Preload-big benchmarks only
- `make bench-compare` - All benchmarks sorted by performance

### Development Targets

- `make fmt` - Format all Go code
- `make vet` - Run go vet on all packages
- `make dev-deps` - Tidy and verify dependencies

## Important Notes

⚠️ **This is an isolated template parsing benchmark**, not a full application benchmark. Results show:

- Template parsing overhead only
- No database or network I/O
- Minimal HTTP routing overhead
- No authentication or middleware
- No frontend framework overhead

Real-world performance will depend on many additional factors not measured here.

## Expected Results

Typical benchmark results (your numbers may vary):

```
BenchmarkPreloadMap-8         5000000    280 ns/op    1024 B/op    8 allocs/op
BenchmarkPreloadBig-8         4500000    320 ns/op    2048 B/op   12 allocs/op  
BenchmarkParseBundle-8         500000   3000 ns/op    4096 B/op   25 allocs/op
BenchmarkParsePrelisted-8      50000  30000 ns/op   16384 B/op  100 allocs/op
BenchmarkParseAll-8            30000  50000 ns/op   32768 B/op  200 allocs/op
```

- **Preload strategies**: Fastest execution, more memory
- **Parse strategies**: Slower execution, less memory  
- **Bundle parsing**: Middle ground for both metrics

## Troubleshooting

### Templates Not Generated

If templates don't generate automatically:

```bash
# Clean and regenerate
make clean
make regen
```

### Benchmark Failures

If benchmarks fail:

```bash
# Ensure templates exist
make regen

# Run tests to verify
make test
```

### Server Won't Start

Check that port 8080 is available:

```bash
# Kill any process using port 8080
lsof -ti:8080 | xargs kill -9

# Or use different port (edit main.go)
```

## License

MIT License - feel free to use this for your own template performance testing.
