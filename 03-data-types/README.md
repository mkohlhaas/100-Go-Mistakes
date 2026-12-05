# Chapter 3 — Data Types

Source examples for **Chapter 3 ("Data Types")** of [*100 Go Mistakes and How to Avoid Them*](https://www.manning.com/books/100-go-mistakes-and-how-to-avoid-them) by Teiva Harsanyi.

Read online: [100go.co](https://100go.co).

This chapter covers mistakes that show up when you work with Go's built-in data types — integers, floats, slices, and maps — plus how values are compared. Each subdirectory is a **standalone Go module** with its own `main.go` (and sometimes `main_test.go`) and `README.md`, so you can run each example in isolation.

## Contents

| Directory | Mistake | What it demonstrates |
|-----------|---------|----------------------|
| `17-octal-literals` | Octal literals | Literals prefixed with `0o`/`0O` are base 8, not base 10 (`0o10` is `8`, not `10`). The explicit prefix introduced in Go 1.13 can still trip up readers who expect decimal. |
| `18-integer-overflows` | Integer overflow | Go never raises on overflow — the result silently wraps. Shows how to guard additions and multiplications against `math.MaxInt`/`math.MinInt` before computing, since `a + b > MaxInt` can itself overflow. |
| `19-floating-points` | Floating-point mistakes | Binary floating point is imprecise (`float32` worse than `float64`), division by zero yields `Inf`/`NaN` instead of panicking, and float addition is not associative — order of operations changes the result. Never compare floats with `==`. |
| `20-slice-length-cap` | Slice length vs capacity | `len` is the usable elements; `cap` is room in the backing array before reallocation. Slices are descriptors over shared arrays, so slicing or `append`-with-spare-capacity can alias and silently corrupt another slice. Copy at boundaries when you need isolation. |
| `21-slice-init` | Inefficient slice initialization | `make([]int, 0)` starts with zero capacity, forcing repeated reallocations and copies as you append. Pre-allocate with `make([]int, 0, n)` or allocate the exact length with `make([]int, n)` and assign by index. Includes benchmarks (~7× faster, ~1 allocation vs ~39). |
| `22-nil-empty-slice` | nil vs. empty slice | A nil slice and an empty non-nil slice both have `len == 0`, but `encoding/json` serializes them as `null` vs `[]`. Confusing them breaks API clients. Check emptiness with `len(s) == 0`, never `s == nil`. |
| `23-checking-slice-empty` | Checking slice empty | `operations != nil` is true for a non-nil empty slice returned by `make([]float32, 0)`, so it wrongly calls a handler with nothing to process. Use `len(operations) != 0` instead — `len(nil)` is `0`, so it handles both nil and empty. |
| `24-slice-copy` | `copy` does not allocate | `copy(dst, src)` never allocates or grows `dst`; it copies only `min(len(dst), len(src))` elements. A nil `dst` copies nothing. Pre-allocate `dst` with `make([]T, len(src))` first. |
| `25-slice-append` | Slice append aliasing | `append` on a slice with spare capacity writes into the shared backing array and can silently overwrite a *different* slice that aliases it. Fix by copying into a fresh `make([]T, n)` slice (`cap == len`) or by capping capacity with the three-index form `s[:i:i]`. |
| `26-slice-memory-leak` | Holding onto small slices of big arrays | Reslicing never copies or frees the backing array, so a tiny sub-slice pins the entire large array (and everything it references) from GC. Copy out only what you need, or nil out dropped references. Includes `capacity-leak/` and `slice-pointers/` examples. |
| `27-map-init` | Map init without a size hint | `make(map[K]V)` starts small and reallocates/rehashes repeatedly as it grows. Pass the expected size as a capacity hint — `make(map[K]V, n)` — to allocate once. Includes benchmarks (~2× fewer allocations, ~half the bytes). |
| `28-map-memory-leak` | Maps don't shrink on delete | Deleting every entry from a map does not free its backing bucket array; the memory stays allocated for the map's lifetime. To reclaim it, replace the map with a fresh `make(...)`. |
| `29-comparing-values` | Comparing values | `==` works only on comparable types; structs with slices/maps/functions won't compile. `interface{}`/`any` comparisons of non-comparable concrete types panic at runtime. Use `reflect.DeepEqual` or an explicit `equal` method instead. |

## How to run

Each subdirectory is its own module, so run from inside the one you want:

```bash
cd 03-data-types/17-octal-literals
go vet ./...
go run .
```

Some directories contain benchmarks instead of (or in addition to) a runnable program:

```bash
cd 03-data-types/21-slice-init
go test -bench=. -benchmem -run=^$ .
```

The subdirectory READMEs explain the bug and the fix for each example in detail, with code listings.

## Related chapters

This repository is organized by chapter:

- `02-code-project-organization` — Code Project Organization
- `03-data-types` — Data Types (this chapter)
- `04-control-structures` — Control Structures
- `05-strings` — Strings
- `06-functions-methods` — Functions and Methods
- `07-error-management` — Error Management
- `08-concurrency-foundations` — Concurrency Foundations
- `09-concurrency-practice` — Concurrency Practice
- `10-standard-lib` — Standard Library
- `11-testing` — Testing
- `12-optimizations` — Optimizations

See the [root README](../README.md) for the full project overview.