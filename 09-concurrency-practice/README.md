# Chapter 9 — Concurrency Practice

Companion code for **chapter 9 (concurrency practice)** of [*100 Go Mistakes and How to Avoid Them*](https://www.manning.com/books/100-go-mistakes-and-how-to-avoid-them) by Teiva Harsanyi.

Each subdirectory is a self-contained Go program (`package main`) demonstrating one concurrency mistake and the idiomatic way to fix it. Every example can be run on its own:

```bash
go run .
```

Most examples also benefit from the race detector:

```bash
go run -race .
```

## Exercises in this chapter

| # | Directory | Mistake / topic | Key takeaway |
|---|-----------|-----------------|--------------|
| 61 | [`61-inappropriate-context`](./61-inappropriate-context) | Passing an inappropriate `context.Context` to goroutines that outlive an HTTP request | Don't pass `r.Context()` to background work; don't blindly use `context.Background()` either. Detach cancellation while forwarding request-scoped values, or use a dedicated service context. |
| 62 | [`62-starting-goroutine`](./62-starting-goroutine) | Starting goroutines | Correct ways to launch goroutines and wait for them. |
| 63 | [`63-goroutines-loop-variables`](./63-goroutines-loop-variables) | Capturing a loop variable inside a goroutine | Copy the loop variable into a per-iteration local or pass it as an argument. |
| 64 | [`64-select-behavior`](./64-select-behavior) | `select` with multiple ready cases | A `select` picks among ready cases uniformly at random; drain channels before shutting down or you may drop messages. |
| 66 | [`66-nil-channels`](./66-nil-channels) | Nil channels | A nil channel blocks forever and is never selected in a `select`; setting a closed channel to `nil` is the idiomatic way to merge channels without manual closed-flag bookkeeping. |
| 68 | [`68-string-formatting`](./68-string-formatting) | Formatting (`%v` on a `Stringer`) while holding a lock | Formatting a value can call `String()`, which may try to acquire the same mutex → deadlock. Format primitive fields, or validate before locking. |
| 69 | [`69-data-race-append`](./69-data-race-append) | Appending to the same slice from multiple goroutines | Copying a slice copies only the header, not the backing array. Give each goroutine its own copy, serialize with a mutex, or funnel through a channel. Always test with `-race`. |
| 70 | [`70-mutex-slices-maps`](./70-mutex-slices-maps) | Mutex-protected slices and maps | Don't iterate a map after releasing its lock. Either hold the lock for the whole iteration, or copy the entries under the lock and iterate the copy. |
| 71 | [`71-wait-group`](./71-wait-group) | `sync.WaitGroup` misuse | Call `Add` before `Wait` and before the goroutine starts; prefer `wg.Go` (Go 1.24+) which adds and launches atomically. |
| 72 | [`72-cond`](./72-cond) | Busy polling vs. `sync.Cond` | Don't poll a condition. Use `sync.Cond.Wait()` inside a `for` loop re-checking the condition, and wake waiters with `Signal()`/`Broadcast()` after the state changes. |
| 73 | [`73-errgroup`](./73-errgroup) | Manual error propagation vs. `errgroup` | Prefer `golang.org/x/sync/errgroup` for fanning out work: it propagates the first error, cancels the derived context, and synchronizes without races. |
| 74 | [`74-copying-sync`](./74-copying-sync) | Copying a `sync.Mutex` (or any `sync` type) by value | Never copy `sync` types — each copy gets an independent lock. Store `*sync.Mutex` or pass the struct by pointer. `go vet`'s `copylocks` checker catches this. |

> **Note:** Exercises 65 and 67 are not present in this folder (they belong to other chapters of the book), so the numbering jumps from 64 → 66 and 68 → 70.

## How each exercise is organized

Every directory contains:

- `main.go` — runnable example comparing the buggy and fixed approaches
- `README.md` — per-exercise explanation, problem, fix, and run instructions

## Running everything

From this directory:

```bash
go run ./61-inappropriate-context
go run ./62-starting-goroutine
go run ./63-goroutines-loop-variables
go run ./64-select-behavior
go run ./66-nil-channels
go run ./68-string-formatting
go run ./69-data-race-append
go run ./70-mutex-slices-maps
go run ./71-wait-group
go run ./72-cond
go run ./73-errgroup
go run ./74-copying-sync
```

Run any example with `go run -race ./<dir>` to validate it under the race detector.

## Requirements

- Go 1.22+ (Go 1.27+ is used in this environment)

## Reference

This directory is part of the [100 Go Mistakes](https://github.com/teivah/100-go-mistakes) series — chapter 9 (concurrency practice), exercises 61–74.