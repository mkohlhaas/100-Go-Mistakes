# Mistake #40 — Round-Tripping Between `string` and `[]byte`

This code demonstrates why converting back and forth between `string` and `[]byte` is wasteful, and how to avoid it by staying in `[]byte` land.

## The code

Two ways to read from an `io.Reader` and trim surrounding whitespace:

* `getBytes1` — `[]byte` → `string` → `strings.TrimSpace` → `string` → `[]byte` (the mistake: two conversions)
* `getBytes2` — `[]byte` → `bytes.TrimSpace` → `[]byte` (no conversions)

## Why `getBytes1` is wasteful

In Go, converting `[]byte` to `string` copies the bytes (strings are immutable and need their own backing array), and converting `string` back to `[]byte` copies again. `getBytes1` pays that copy cost twice on every call:

```
[]byte --copy--> string --copy--> []byte
```

`getBytes2` trims directly on the `[]byte` with `bytes.TrimSpace`, which avoids the round-trip and can reuse the existing allocation (it just re-slices the input).

The same family of functions exists for `[]byte`: `bytes.Trim`, `bytes.TrimLeft`, `bytes.TrimRight`, `bytes.TrimPrefix`, `bytes.TrimSuffix`, and `bytes.TrimSpace` mirror their `strings` counterparts but operate on slices without any string conversion.

## Run it

```bash
go run main.go
```

Example output:

```
input: "   hello, world!   "
getBytes1: "hello, world!"
getBytes2: "hello, world!"
```

Both produce the same result, but `getBytes2` avoids two full allocations per call.

## Benchmarks

Measured on Go 1.27 with `go test -bench=. -benchmem`. The conversion cost scales with input size, so a small input hides it while a ~1 MB input exposes it clearly:

| Benchmark | Path | ns/op | B/op | allocs/op |
|-----------|------|-------|------|-----------|
| `BenchmarkGetBytes1` | `[]byte → string → []byte` (small input) | 478.7 | 560 | 3 |
| `BenchmarkGetBytes2` | `[]byte → []byte` (small input) | 389.2 | 544 | 2 |
| `BenchmarkGetBytes1Big` | `[]byte → string → []byte` (~1 MB) | 3,578,429 | 4,030,276 | 27 |
| `BenchmarkGetBytes2Big` | `[]byte → []byte` (~1 MB) | 983,230 | 2,129,709 | 25 |

On ~1 MB, the round-trip costs roughly **2.6 ms extra per call** (~3.6× slower) and allocates about **1.9 MB extra** (~2× the memory) compared to staying in `[]byte` land.

Run the benchmarks yourself:

```bash
go test -bench=. -benchmem -run=^$ ./05-strings/40-string-conversion/
```

## Key takeaway

When processing `[]byte`, keep it as `[]byte` as long as possible. Convert to `string` only when you actually need one (for example, to use it as a map key or to call an API that requires strings), and avoid round-trips like `[]byte → string → []byte`.

## References

- [`bytes.TrimSpace`](https://pkg.go.dev/bytes#TrimSpace)
- [`strings.TrimSpace`](https://pkg.go.dev/strings#TrimSpace)
- [100 Go Mistakes — mistake #40: string conversion](https://100go.co)
