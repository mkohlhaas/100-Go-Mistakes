# 11 — Testing

Examples from **Chapter 11: Testing** of *100 Go Mistakes and How to Avoid Them*.

This directory contains small, runnable Go examples that illustrate common testing mistakes and how to fix them. Each subdirectory is a standalone Go package (or set of packages) with its own `main.go`/`main_test.go` files, so you can run the tests in any one of them independently:

```bash
go test -v ./<subdirectory>/
```

## What's inside

| Directory | Item | Topic |
|-----------|------|-------|
| `82-categorizing-tests/` | 82 | Categorizing tests: build tags (`integration`) and `testing.Short()`/`-short` mode to separate unit from integration tests and fast from long-running tests |
| `85-table-driven-tests/` | 85 | Table-driven tests: replacing many one-function-per-case tests with a single `t.Run`/subtest table driven by `t.Parallel()` |
| `86-sleeping/` | 86 | Never `time.Sleep` in tests to wait for async work; use channels (or `WaitGroup`/`context`) to wait on the actual completion signal |
| `87-time-api/` | 87 | Testing code that calls `time.Now()`: four listings evolving from a flaky, wall-clock-dependent `Cache` to passing the already-computed threshold time in |
| `88-utility-package/` | 88 | Standard-library test utilities: `net/http/httptest` (in-process handler tests + throwaway test server) and `testing/iotest` (reader testing helpers) |
| `89-benchmark/` | 89 | Benchmarking pitfalls: dead-code elimination, the observer effect (cache locality from data reuse), `ResetTimer` vs `StopTimer`/`StartTimer`, and benchmarking eliminated stores |
| `90-testing-features/` | 90 | Other testing package features: external test packages (`package foo_test`), `TestMain` + `t.Cleanup` setup/teardown, and not passing `*testing.T` into utility helpers |

### 82 — Categorizing tests

Split into two flavors:

* `build-tags/` — unit vs. integration tests using Go build tags (`//go:build integration`). Integration tests compile only with `-tags integration` and additionally skip unless `INTEGRATION=true` is set, so they never accidentally run against a shared/staging database.
* `short-mode/` — fast vs. long-running tests using `testing.Short()`. Run `go test -short` on every commit/PR for quick feedback; run the full suite (without `-short`) in a nightly job.

### 85 — Table-driven tests

Compares writing one test function per case (repetitive, hard to maintain) against a single table-driven test that iterates a map of cases with `t.Run` and `t.Parallel()`. The table-driven version is the idiomatic Go approach.

### 86 — Sleeping in tests

A test that asserts on values published by a background goroutine. The sleeping approach (`time.Sleep`) is flaky, slow, and fragile. The correct approach blocks on a channel until the goroutine actually publishes, making the test deterministic and fast. Run with `-race` to confirm.

### 87 — Time API

`Cache.TrimOlderThan` calls `time.Now()` internally, which makes tests timing-dependent. Four listings show the evolution:

1. **listing1** — the mistake: `time.Now()` inside the method (and in the test).
2. **listing2** — incomplete fix: injects a `now` field but the method still calls `time.Now()`.
3. **listing3** — pass `now time.Time` as a parameter; deterministic, but the cache still does time math.
4. **listing4** — best fix: pass the already-computed cutoff `time.Time`; the cache knows nothing about clocks.

Run each listing separately (`go test ./listing1/`, etc.) or all at once with `go test ./...`.

### 88 — Utility package

* `httptest/` — test HTTP handlers in-process with `httptest.NewRecorder` and test clients against a throwaway `httptest.NewServer` (no real network, free port, offline-friendly).
* `iotest/` — test `io.Reader` implementations with `iotest.TestReader` and wrap readers with `iotest.TimeoutReader` to exercise timeout handling (Go 1.16+).

### 89 — Benchmarking

* `compiler-optimizations/` — dead-code elimination can make a benchmark measure nothing; store results so the compiler cannot discard them.
* `observer-effect/` — reusing data across iterations warms the CPU cache; reallocating each iteration leaves it cold. The benchmark structure itself changes what you measure.
* `timer/` — `b.ResetTimer()` after one-time setup is correct; putting setup inside the loop with `StopTimer`/`StartTimer` runs it `b.N` times without measuring it.
* `wrong-assumptions/` — storing into a value that is never read lets the optimizer eliminate the store entirely; always make benchmark work observable (use the result, sink it).

### 90 — Testing package features

* `different-package/` — write tests in an external test package (`package counter_test`) so they exercise only the public API, like real consumers. Use internal tests (`package counter`) only when you must reach unexported symbols.
* `setup-teardown/` — `TestMain(m *testing.M)` for package-wide setup/teardown (once per package) and `t.Cleanup` for per-test cleanup that always runs, even on failure. Demonstrated against a real SQLite database with no Docker required.
* `utility-function/` — don't pass `*testing.T` into helper functions; it couples them to the test framework and prevents reuse outside tests. Return errors instead and let the caller decide. `t.Helper()` only changes where failures are reported — it does not decouple the helper.

## Running everything

From this directory:

```bash
# Run all tests
go test ./...

# Verbose output
go test -v ./...

# With race detector
go test -race ./...

# Benchmarks
go test -bench=. -benchmem ./89-benchmark/...
```

Because each subdirectory is its own module-less package under the parent `100-go-mistakes` module, run from the `11-testing` directory (or use `./...` from any subdirectory you care about).

## Key takeaways

* Categorize tests so CI stays fast: build tags for integration tests, `-short` for long-running tests.
* Prefer table-driven tests with subtests and `t.Parallel()`.
* Never sleep in tests; synchronize on real completion signals (channels, `WaitGroup`, `context`).
* Don't call `time.Now()` in testable code; pass time in, ideally pre-computed.
* Use `httptest` and `iotest` from the standard library instead of real networks or hand-rolled reader stubs.
* Benchmark carefully: watch out for dead-code elimination, cache effects, and timer setup mistakes.
* Test through the public API via external test packages; keep helpers free of `*testing.T`.

## Source

These examples accompany *100 Go Mistakes and How to Avoid Them* (Manning), Chapter 11: Testing, items 82–90.