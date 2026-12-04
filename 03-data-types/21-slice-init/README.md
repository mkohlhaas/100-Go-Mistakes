# 21-slice-init — Inefficient slice initialization

This code demonstrates **mistake #21 from "100 Go Mistakes":** building a result slice by appending to a slice that starts with zero capacity, which forces repeated reallocations and copies.

## The mistake

```go
func convertEmptySlice(foos []int) []int {
    bars := make([]int, 0)   // length 0, capacity 0

    for i := range foos {
        bars = append(bars, i)
    }
    return bars
}
```

`make([]int, 0)` creates a slice with **zero length and zero capacity**. Every `append` that exceeds the current capacity forces Go to:

1. Allocate a new, larger backing array
2. Copy all existing elements over
3. Discard the old array

With one million elements, that means many reallocations and copies — the most expensive way to build a slice.

## Better approaches

Pre-allocate so there is at most one allocation:

```go
// Option 1: pre-allocate capacity, append
func convertGivenCapacity(foos []int) []int {
    bars := make([]int, 0, len(foos))   // capacity known up front

    for i := range foos {
        bars = append(bars, i)
    }
    return bars
}

// Option 2: allocate exact length, assign by index (best when size is known)
func convertGivenLength(foos []int) []int {
    bars := make([]int, len(foos))

    for i := range foos {
        bars[i] = i
    }
    return bars
}
```

- `make([]int, 0, n)` — reserves capacity up front, so `append` never reallocates. One allocation total.
- `make([]int, n)` — allocates once and assigns by index, avoiding `append` overhead entirely. Use this when you know the final size.

## How to run

From this directory:

```sh
go test -bench=. -benchmem -run=^$ .
```

- `-bench=.` runs all benchmarks
- `-benchmem` reports memory allocations per op
- `-run=^$ ` skips tests (there are none here anyway)

## Benchmark results

```
BenchmarkConvert_EmptySlice-16         63   24989361 ns/op  41678361 B/op   39 allocs/op
BenchmarkConvert_GivenCapacity-16     412   2696113 ns/op   8003586 B/op    1 allocs/op
BenchmarkConvert_GivenLength-16       474   2641400 ns/op   8003587 B/op    1 allocs/op
```

| Approach | Time / op | Allocs / op | Bytes / op |
|---|---|---|---|
| `make([]int, 0)` + append | ~25 ms | 39 | ~42 MB |
| `make([]int, 0, n)` + append | ~2.7 ms | 1 | ~8 MB |
| `make([]int, n)` + index | ~2.6 ms | 1 | ~8 MB |

`convertEmptySlice` is roughly **7× slower** than the pre-allocated versions because of repeated reallocations and copying. The two pre-allocated versions are close, but `GivenLength` (assign by index) is slightly cleaner and avoids `append` overhead entirely.

## Takeaway

When you know how many elements a result slice will hold, don't start with `make([]T, 0)` and append. Either pre-allocate capacity with `make([]T, 0, n)`, or — ideally — allocate the exact length with `make([]T, n)` and populate by index.
