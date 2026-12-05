# 08-concurrency-foundations

Chapter 8 — **Concurrency Foundations** — from [*100 Go Mistakes and How to Avoid Them*](https://www.manning.com/books/100-go-mistakes-and-how-to-avoid-them).

This directory contains working Go examples for mistakes **56 through 60**, each in its own subdirectory with its own README:

| Directory | Mistake | Topic |
|-----------|---------|-------|
| `56-faster/` | #56 | Naive concurrency can be slower than sequential — mergesort benchmarks |
| `58-races/` | #58 | Data races and the Go memory model — happens-before edges |
| `59-workload-type/` | #59 | Ignoring workload type — sequential vs. worker pool |
| `60-contexts/` | #60 | `context.Context` — cancellation, timeouts, request-scoped values |

Each subdirectory is a self-contained Go program you can `go run` (or `go test` for benchmarks) on its own. Read the per-directory README for details on what it demonstrates, how to run it, and what outcome to expect.

## Prerequisites

- **Go 1.24 or newer** — some benchmarks use `testing.B.Loop()`, introduced in Go 1.24.
- Check your version:

  ```sh
  go version
  ```

## Running an example

Change into one of the subdirectories and run:

```sh
cd 56-faster
go test -bench=. -benchmem -count=3   # for benchmarks
go run .                               # for plain programs
```

See each subdirectory's README for the exact commands and flags.

## How this fits in the book

Chapter 8 builds the concurrency foundations needed to avoid the rest of the book's concurrency mistakes:

1. **#56 — Concurrency is not free.** Spawning goroutines has scheduling overhead; naive parallelism (two goroutines per recursive split) can be slower than a sequential solution, and a threshold cutoff restores the win.
2. **#58 — Races and the memory model.** Without a happens-before edge (channel rendezvous, mutex, `sync/atomic`), concurrent reads/writes are data races with nondeterministic results — verify with `go run -race`.
3. **#59 — Workload type matters.** Match concurrency to the work: CPU-bound, independent, chunky tasks benefit from a worker pool; cheap per-item or ordered work over a sequential `io.Reader` is better done sequentially.
4. **#60 — Contexts.** Pass `context.Context` through the call stack, check `<-ctx.Done()` in blocking functions, use `context.WithTimeout`/`context.WithCancel` for deadlines and cancellation, and use private key types for `context.WithValue`.

## Related

- Book: [*100 Go Mistakes and How to Avoid Them*](https://www.manning.com/books/100-go-mistakes-and-how-to-avoid-them), Chapter 8
- Go blog: [Concurrency is not parallelism](https://go.dev/blog/concurrency-is-not-parallelism)
- Go Memory Model: https://go.dev/ref/mem
