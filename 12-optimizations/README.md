# Chapter 12 — Optimizations

This directory contains the Go examples for **chapter 12, "Optimizations"**, of
[*100 Go Mistakes and How to Avoid Them*](https://www.manning.com/books/100-go-mistakes-and-how-to-avoid-them)
by Teiva Harsanyi, covering **mistakes #91 through #96**.

Each subdirectory is a standalone example showing a performance mistake and how
to fix it, with runnable code, benchmarks, and an explanation.

## Contents

| Directory | Mistake | Topic |
|-----------|---------|-------|
| `91-cpu-caches/` | #91 | Ignoring how CPU caches work (cache line, predictability, slice of structs) |
| `92-false-sharing/` | #92 | False sharing — contending fields on the same cache line |
| `93-instruction-level-parallelism/` | #93 | Missing instruction-level parallelism |
| `94-data-alignment/` | #94 | Poor data alignment / struct field ordering |
| `95-stack-heap/` | #95 | Returning a pointer to a local variable (heap escape) |
| `96-reduce-allocations/` | #96 | Reducing allocations (inline map lookups, `sync.Pool`) |

Each example directory contains its own `main.go` (and usually `main_test.go`
with benchmarks plus a `README.md`).

## How to run

Go to any example directory and run its benchmarks:

```bash
cd 92-false-sharing
go test -bench=. -benchmem
```

Or run a standalone program:

```bash
cd 96-reduce-allocations/compiler
go run main.go
```

Run escape analysis to see where the compiler puts variables:

```bash
go build -gcflags="-m" .
```

## What you'll learn

- **#91 CPU caches**: how spatial/temporal locality affects performance; why
  striding through a slice (`i += 8`) can be slower than walking it linearly
  because you skip data already warmed in a cache line.
- **#92 False sharing**: two goroutines writing to different fields on the same
  64-byte cache line cause cache-line ping-pong between CPU cores. The fix is
  padding fields so they land on separate cache lines.
- **#93 Instruction-level parallelism**: writing loops so the CPU can execute
  independent iterations in parallel (e.g., accumulating multiple partial sums)
  instead of one dependency chain.
- **#94 Data alignment**: struct field ordering affects struct size and padding;
  grouping fields by size reduces wasted bytes and improves cache usage.
- **#95 Stack vs heap**: returning `&z` from a local variable forces `z` to
  escape to the heap (one allocation per call). Return by value when possible,
  and let the caller take the address if needed.
- **#96 Reduce allocations**: small changes like converting `[]byte` to
  `string` inline inside a map index (`c.m[string(bytes)]`) let the compiler
  skip an intermediate allocation; `sync.Pool` reuses buffers across requests
  instead of allocating fresh ones.

## Further reading

- *100 Go Mistakes and How to Avoid Them*, Teiva Harsanyi, chapter 12
- [Go memory model](https://go.dev/ref/mem)
- [Go escape analysis](https://go.dev/doc/go1.9#escape_analysis)
- [Go garbage collector guide](https://go.dev/doc/gcguide)
