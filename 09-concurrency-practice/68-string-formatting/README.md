# 68 — String formatting while holding a lock

Part of the **100 Go Mistakes** concurrency practice series (see `09-concurrency-practice`).

## The mistake

`fmt.Errorf` (and `fmt.Sprintf`) with the `%v` verb on a value that implements `fmt.Stringer` calls that type's `String()` method. If `String()` acquires the same mutex that the caller already holds, the program deadlocks — Go's `sync.Mutex` / `sync.RWMutex` are **not reentrant**.

In this example `Customer` has:

- a `sync.RWMutex` guarding `id` and `age`
- a `String()` method that takes an `RLock`

`UpdateAge1` holds a write lock (`Lock`) and then builds an error message with `%v` on `c`, which invokes `String()` → `RLock` → deadlock.

## The code

```go
func (c *Customer) UpdateAge1(age int) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if age < 0 {
		return fmt.Errorf("age should be positive for customer %v", c) // deadlock!
	}

	c.age = age
	return nil
}
```

Running `main()` with an invalid age (`-1`) deadlocks on the first call and never reaches `UpdateAge2` or `UpdateAge3`.

## Variants compared

| Method | Locking | Format string | Result |
|--------|---------|---------------|--------|
| `UpdateAge1` | locks before check | `%v` on `c` | **Deadlock** — `String()` tries to `RLock` while the write lock is held |
| `UpdateAge2` | validates before locking | `%v` on `c` | No deadlock, but check and write are not atomic (TOCTOU race) |
| `UpdateAge3` | locks before check | `%s` on `c.id` | **Correct** — no `String()` call, validation and write are atomic |

## The fix

Never format a `Stringer` with `%v` (or `%+v`, `%#v`) while holding its mutex. Either:

1. Validate before acquiring the lock (`UpdateAge2`), accepting that the check and mutation aren't atomic, or
2. Format only primitive fields with `%s`/`%d` while holding the lock (`UpdateAge3`), which is the correct approach when the check and mutation must be atomic.

## How to run

```bash
go run main.go
```

Expected behavior: the program deadlocks on `UpdateAge1` (you'll need to Ctrl+C it). Comment out the `UpdateAge1` call to see `UpdateAge2` and `UpdateAge3` run to completion.

## Key lesson

`%v` on a struct is not just formatting — it may invoke methods that touch shared state. When a mutex is held, any formatting that calls `String()`, `Error()`, or other methods on the guarded type can deadlock. Format primitive fields, or validate before locking.

## How to avoid this

You can't tell at a glance whether `%v` on a value will run code — Go interfaces are satisfied implicitly, so there's no `implements Stringer` marker. Assume any non-primitive value might invoke `String()`/`Error()` unless you've confirmed otherwise.

**Compile-time check:** assert the interface near the type definition. If the type lacks the method, the code won't compile:

```go
var _ fmt.Stringer = (*Customer)(nil) // compiles only if *Customer has String() string
var _ error        = (*Customer)(nil) // compiles only if *Customer has Error() string
```

**Defensive rule under a held lock:** format only primitive fields (`%s` on a `string`, `%d` on an `int`, etc.) or values you've verified don't implement `Stringer`/`error`. Never pass the guarded struct itself to `%v`, `%+v`, `%s`, or `%w` while holding its mutex.

## TOCTOU explained

`UpdateAge2` avoids the deadlock by validating *before* acquiring the lock, but it introduces a different problem: the **check** (`age < 0`) and the **write** (`c.age = age`) are no longer atomic. This is a **TOCTOU** race — **Time-Of-Check to Time-Of-Use**.

Between the moment the program checks that `age` is valid and the moment it writes `c.age`, another goroutine could mutate the same state. The program acts on information that may already be stale, so the validation does not actually guard the mutation.

| Aspect | `UpdateAge2` (validate before lock) | `UpdateAge3` (lock, then format primitive) |
|--------|-------------------------------------|--------------------------------------------|
| Deadlock | No | No |
| Check and write atomic? | **No** — TOCTOU race | **Yes** |

**Rule:** whatever you check must be the state you act on. Hold the lock (or use an atomic primitive) across *both* the check and the mutation so they happen as one indivisible step.

## Reader–writer locks, and a Rust comparison

Go's `sync.RWMutex` enforces the same reader–writer discipline that Rust's borrow checker enforces at compile time:

- **One writer excludes everyone.** While a goroutine holds `mutex.Lock()` (a write lock), no other goroutine can acquire `Lock()` or `RLock()`. Rust's equivalent is `&mut T`: one mutable borrow excludes every other borrow — reads and writes.
- **Many readers can proceed together.** Multiple goroutines can hold `mutex.RLock()` simultaneously, just as Rust allows many `&T` immutable borrows to coexist.
- **Read-only still needs the lock when it reads shared state.** `String()` only *reads* `id` and `age`, but because those fields are shared and mutable, `String()` still takes `RLock()`. Dropping it would race with concurrent `UpdateAge` writes.

The difference is enforcement: **Rust checks reader–writer exclusivity at compile time** (via the borrow checker), while **Go enforces it at runtime** — a writer blocks until readers release, and a reader blocks until writers release. Also, Go's mutexes are **not reentrant**: the same goroutine calling `Lock()` twice deadlocks itself.
