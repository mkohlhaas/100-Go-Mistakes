# 56-faster — Mergesort benchmark

This directory contains three implementations of mergesort side-by-side, plus Go
benchmarks to compare them:

| Implementation | Description |
|---|---|
| `sequentialMergesort` | Straightforward recursive mergesort |
| `parallelMergesortV1` | Spawns two goroutines per recursive call (naive parallelization) |
| `parallelMergesortV2` | Falls back to sequential mergesort below a `max` size threshold |

The goal of this example is to show that naive concurrency can be *slower* than
a sequential solution due to goroutine scheduling overhead, and how a threshold
cutoff (V2) mitigates that.

## Prerequisites

- Go 1.24 or newer (benchmarks use `testing.B.Loop()`, introduced in Go 1.24)

Check your version:

```sh
go version
```

## Running the benchmarks

From this directory:

```sh
go test -bench=.
```

The simplest invocation; `-benchmem` (memory stats) and `-count=` (repeat runs) are optional refinements explained below:

```sh
go test -bench=. -benchmem -count=3
```

### Explanation of flags

| Flag | Meaning |
|---|---|
| `-bench=.` | Run all benchmarks matching the regex (`.` matches everything) |
| `-benchmem` | Report memory allocations per operation |
| `-count=3` | Run each benchmark 3 times to smooth out noise |
| `-run=^$` | Skip tests (no tests exist here; avoids `--- PASS` clutter) |

### Run a single benchmark

```sh
go test -run=^$ -bench=Benchmark_sequentialMergesort -benchmem -count=5
```

### Run all three and compare

```sh
go test -run=^$ -bench=. -benchmem -count=5
```

### CPU profile

To see where time is spent (useful for understanding goroutine overhead):

```sh
go test -run=^$ -bench=Benchmark_parallelMergesortV1 -benchmem -cpuprofile=cpu.prof
go tool pprof -top cpu.prof
```

## Benchmark setup

Each benchmark sorts a fresh slice of 10,000 random integers per iteration.
Timing stops around slice generation so only the sort itself is measured:

```go
for b.Loop() {
    b.StopTimer()
    input := getRandomElements()
    b.StartTimer()
    // sort
}
```

The sorted result is assigned to a package-level `global` variable so the
compiler cannot elide the sort call.

## Expected outcome

V1 typically runs *slower* than the sequential version because every recursive
split launches two goroutines, and the scheduler overhead dwarfs the parallel
work at small slice sizes. V2 usually beats V1 because it switches to the
sequential implementation once `len(s) <= max` (currently `max = 4096`),
avoiding excessive goroutine creation.

Run the benchmarks and compare `ns/op` across the three implementations to see
the effect yourself.

## Benchmark results

Example output from `go test -bench=. -benchmem -count=1` on an
AMD Ryzen 7 2700 (16 logical CPUs), Go 1.24, with `max = 4096`:

```text
goos: linux
goarch: amd64
pkg: 100-go-mistakes/08-concurrency-foundations/56-faster
cpu: AMD Ryzen 7 2700 Eight-Core Processor
Benchmark_sequentialMergesort-16   492   2331192 ns/op  996131 B/op   3855 allocs/op
Benchmark_parallelMergesortV1-16   279   4241667 ns/op 2258282 B/op  35054 allocs/op
Benchmark_parallelMergesortV2-16   1551   1256645 ns/op  996459 B/op   3864 allocs/op
```

| Implementation | ns/op | vs sequential | B/op | allocs/op |
|---|---:|---:|---:|---:|
| `sequentialMergesort` | ~2.3M | 1× | ~996 KB | ~3855 |
| `parallelMergesortV1` | ~4.2M | ~1.8× slower | ~2.3 MB | ~35k |
| `parallelMergesortV2` | ~1.3M | ~1.9× faster | ~996 KB | ~3864 |

Your numbers will vary by CPU and Go version, but the ordering should hold:
naive concurrency (V1) is the slowest, while the threshold cutoff (V2) beats
the sequential version.