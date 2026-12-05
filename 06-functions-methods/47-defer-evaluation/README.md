# Mistake 47 — Defer evaluation

This directory accompanies **mistake 47 — Defer evaluation** of *100 Go Mistakes and How to Avoid Them*.

## The mistake

Go evaluates a `defer` statement's arguments **when the `defer` statement runs**, not when the deferred call executes:

```go
var status string
defer notify(status)   // status is copied here: ""

status = "success"
return nil
// deferred notify() prints "", not "success"
```

Because arguments are evaluated eagerly, passing a value-type argument snapshots the variable's current (often zero) value. Later reassignments have no effect on what the deferred call observes.

Whether that's a **mistake** depends on your intent:

- If you expected the deferred call to report the **latest** value (e.g. the final `status`), eager evaluation is the bug — use a pointer or a closure to read the current value at execution time (`args/`).
- If you expected the deferred call to **freeze** the value as it was at defer time (e.g. `"foo"`), eager evaluation is actually what you want — but watch out for pointer receivers, which capture the pointer and see later mutations (`receiver/pointer/`).

## What this directory contains

| Directory | What it covers |
|-----------|----------------|
| [`args/`](args/) | Passing arguments to a deferred call — value args snapshot at defer time; pointers and closures read the latest value at execution time. |
| [`receiver/pointer/`](receiver/pointer/) | A deferred method with a **pointer receiver** captures the pointer, so mutations after the `defer` are visible when the call runs (prints `"bar"`). |
| [`receiver/value/`](receiver/value/) | A deferred method with a **value receiver** copies the struct at defer time, so later mutations are not visible (prints `"foo"`). |

### `args/` — arguments

`f1` (the bug) passes `status` by value to `defer notify(status)` / `defer incrementCounter(status)`; both calls print the empty string because `status` was `""` when the `defer`s ran.

Two fixes:

- **Pass a pointer** (`f2`): `defer notifyPtr(&status)` — the deferred call dereferences `status` at execution time and sees the final value.
- **Wrap in a closure** (`f3`): `defer func() { notify(status); incrementCounter(status) }()` — the closure captures `status` by reference.

See [`args/main.go`](args/main.go) and [`args/README.md`](args/README.md).

### `receiver/pointer/` — pointer receiver

**The buggy code** captures the pointer `s`, so mutating the struct after the `defer` changes what the deferred method sees:

```go
s := &Struct{id: "foo"}
defer s.print()  // keeps referencing *s
s.id = "bar"
// prints "bar"   ← usually not what you want when capturing "the value right now"
```

**The fix** freezes the value at defer time by copying the field into a local variable:

```go
s := &Struct{id: "foo"}
id := s.id        // id = "foo", copied now
defer fmt.Println(id)  // "foo" is captured at defer time
s.id = "bar"      // doesn't affect id
// prints "foo"   ← the value as it was when the defer ran
```

or pass the value into a closure argument:

```go
defer func(id string) { fmt.Println(id) }(s.id)
s.id = "bar"
// prints "foo"
```

See [`receiver/pointer/main.go`](receiver/pointer/main.go) and [`receiver/pointer/README.md`](receiver/pointer/README.md).

### `receiver/value/` — value receiver

```go
s := Struct{id: "foo"}
defer s.print()  // s is copied here (id == "foo")
s.id = "bar"
// prints "foo"
```

With a value receiver, `defer s.print()` copies the struct at defer time. The later mutation does not affect the copy, so the deferred call prints `"foo"` — the value it had when the `defer` ran.

To capture the updated value, use a pointer receiver or defer a closure that reads `s` at execution time.

See [`receiver/value/main.go`](receiver/value/main.go) and [`receiver/value/README.md`](receiver/value/README.md).

## Rules of thumb

1. **`defer` evaluates arguments immediately.** Whatever you pass is fixed (copied) at the `defer` statement, not at function return.
2. **To observe the latest value, pass a pointer** to the variable, or **wrap the call in a closure** that reads the variable at execution time.
3. **Pointer receivers capture the pointer**, not the data it points to. Mutating the pointed-to struct after the `defer` changes what the deferred method sees. Capture fields explicitly if you want the value frozen at defer time.
4. **Value receivers copy the struct** at defer time. Mutating the original afterward does not affect the deferred call.

## How to run

```bash
go run ./args/main.go
go run ./receiver/pointer/main.go
go run ./receiver/value/main.go

go vet ./...
go test ./...
```

Expected output:

- `args/`: `f1` prints empty values; `f2` and `f3` print `notify: success` / `increment: success`.
- `receiver/pointer/`: prints `bar`.
- `receiver/value/`: prints `foo`.

Each subdirectory also has its own README with the mistake, the fix, and a "rules of thumb" summary specific to that example.

## Source

Adapted from *100 Go Mistakes and How to Avoid Them* (Manning). Read online at [100go.co](https://100go.co).