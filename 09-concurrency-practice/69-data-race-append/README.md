# 69 - data race on append

Companion code for **chapter 9 (concurrency practice)**, exercise 69 of [*100 Go Mistakes and How to Avoid Them*](https://www.manning.com/books/100-go-mistakes-and-how-to-avoid-them).

This program demonstrates that appending to the same slice from multiple goroutines is a **data race**. A slice is just a header (pointer, length, capacity) over a shared backing array, and concurrent appends can write to the same array position and race on the length field.

## What the code does

`main.go` provides five listings, `Listing1` through `Listing5`, run by `main()`.

| Listing | What it does | Safe? |
|---------|--------------|-------|
| Listing1 | Appends to a shared slice with **no** spare capacity (`make([]int, 1)`). Each append allocates a new backing array, so the race detector stays quiet — but the pattern is still unsafe. | ⚠️ Unsafe pattern |
| Listing2 | Appends to a shared slice **with** spare capacity (`make([]int, 0, 1)`). Both goroutines write to the same index of the shared backing array — `go run -race` flags a data race. | ❌ Data race |
| Listing3 | Each goroutine appends to its own private copy (`make` + `copy`). No shared memory, so no race. | ✅ Safe |
| Listing4 | Serializes appends with a `sync.Mutex`. Only one goroutine appends at a time. | ✅ Safe |
| Listing5 | Funnels values through a channel to a single appending goroutine; no other goroutine touches the slice. | ✅ Safe |

### Listing1 — appending to a shared slice, no spare capacity (latent problem)

```go
func Listing1() {
	s := make([]int, 1) // len = 1, cap = 1
	fmt.Println(s)

	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			s1 := append(s, 1)
			fmt.Println(s1)
		})
	}
	wg.Wait()
}
```

Both goroutines append to `s`. Because `s` has no spare capacity (`len == cap == 1`), each append allocates a **new** backing array, so the race detector stays quiet and both goroutines print their own `[0 1]`.

**Production behavior:** It doesn't crash and doesn't race today — but only by accident. The pattern (multiple goroutines appending to the same slice header) is still unsafe. If someone later changes the allocation to `make([]int, 0, 1)` or `make([]int, 0, 2)` to avoid reallocation, Listing1 silently becomes Listing2: a real data race that corrupts data under load.

### Listing2 — appending to a shared slice, spare capacity (data race)

```go
func Listing2() {
	s := make([]int, 0, 1) // len = 0, cap = 1
	fmt.Println(s)

	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			s1 := append(s, 1)
			fmt.Println(s1)
		})
	}
	wg.Wait()
}
```

Both goroutines append to `s`. Because `s` has spare capacity (`len == 0, cap == 1`), both appends write to the same index of the **shared** backing array concurrently, racing on that array and on the length field. `go run -race` flags it:

```
==================
WARNING: DATA RACE
Write at 0x... by goroutine 11:
  main.Listing2.func1()
      ...

Previous write at 0x... by goroutine 10:
  main.Listing2.func1()
      ...

Found 1 data race(s)
exit status 66
```

**Production behavior:** This is undefined behavior in Go. It might not crash at all — instead it can silently lose appends (one goroutine overwrites the other's value) and ship corrupted data that's hard to trace back to the race. Or a corrupted slice header can cause a later panic (`index out of range`, `slice bounds out of range`, nil-pointer dereference). You cannot rely on it crashing, which is what makes it dangerous in production.

With a longer slice (e.g. `make([]int, 0, 2)` where both append past the current length), one goroutine can even overwrite the other's value, so appends can be silently lost.

**Is Listing2 a Heisenbug?** Without the race detector, yes — whether the two goroutines actually collide depends on scheduler timing, so it can appear to work in development and testing, then fail under production load. Adding logging or changing timing can make it harder to reproduce. With `go run -race`, no — the race detector deterministically flags the concurrent write every time, turning it into a reproducible failure rather than a guessing game.

## The rule

**Never concurrently append to a shared slice.** Reading a shared slice is fine; appending from multiple goroutines without synchronization is a data race. If multiple goroutines need to contribute to one slice, pick one safe pattern:

- give each goroutine its own private copy and append to that, or
- serialize appends with a `sync.Mutex`, or
- funnel all values through a channel to a single appending goroutine.

## Key takeaway

- Copying a slice copies only the header — the pointer, length, and capacity — **not** the backing array. Two slices sharing a backing array that are appended to concurrently race on that array.
- Before appending from multiple goroutines, give each goroutine its own copy (as `Listing3` does), serialize access with a `sync.Mutex` (as `Listing4` does), or funnel values through a channel to a single appending goroutine (as `Listing5` does).
- Always race-test concurrent code with `go run -race` / `go test -race`.

## How to run

```bash
go run .
```

Run with the race detector to catch the data race in `Listing2`:

```bash
go run -race .
```

`Listing4` and `Listing5` wait for their goroutines with a `sync.WaitGroup` and a `done` channel respectively, so no sleeps are needed.

Example output (without `-race`):

```
=== listing1: appending to a shared slice (no spare capacity) ===
[0]
[0 1]
[0 1]
=== listing2: appending to a shared slice (spare capacity) ===
[]
[1]
[1]
=== listing3: appending to private copies ===
[]
[1]
[1]
=== listing4: serializing appends with a sync.Mutex ===
[]
[1]
[1 1]
=== listing5: funneling values through a channel ===
[]
[1]
[1 1]
final: [1 1]
done
```

With `go run -race .`, `Listing2` is flagged as a data race and the program exits with status 66; `Listing1`, `Listing3`, `Listing4`, and `Listing5` pass cleanly.

## Observations

**Listing2 with spare capacity** (`make([]int, 0, 1)`):

```
==================
WARNING: DATA RACE
Write at 0x... by goroutine 11:
  main.Listing2.func1()
      ...

Previous write at 0x... by goroutine 10:
  main.Listing2.func1()
      ...

==================
Found 1 data race(s)
exit status 66
```

## Requirements

- Go 1.27+

## Related

Part of the [100 Go Mistakes](https://github.com/teivah/100-go-mistakes) series — exercise 69: data race on slice append.
