# 54 — Handle errors from deferred calls

Example for mistake **#54** from *100 Go Mistakes and How to Avoid Them*: ignoring errors returned by deferred functions (here, `*sql.Rows.Close`).

## The problem

```go
rows, err := db.Query(query, clientID)
if err != nil {
    return 0, err
}
defer rows.Close()   // error from Close() is silently discarded
```

`rows.Close()` can fail (e.g. a network or cursor error while releasing server-side resources).  
`defer rows.Close()` discards that error, so failures go unnoticed and resources may leak or be left in an inconsistent state.

## What's in `main.go`

| Function | Approach | Drawback |
|----------|----------|----------|
| `getBalance1` (recommended) | Named returns + `errors.Join` | Requires Go 1.20+; caller must use `errors.Is`/`errors.As` to inspect individual errors. |
| `getBalance2` | `defer rows.Close()` | Error from `Close()` is silently ignored. |
| `getBalance3` | `defer func() { _ = rows.Close() }()` | Same as above, just explicit about ignoring. |
| `getBalance4` | Named returns + deferred closure | Captures both errors but logs/drops the close error when a primary error exists. |

## Recommended pattern

When both the primary error and the cleanup error are independently actionable, combine them with `errors.Join` (Go 1.20+). Use named return values so the deferred closure can reassign `err`:

```go
func getBalance(db *sql.DB, clientID string) (balance float32, err error) {
    rows, err := db.Query(query, clientID)
    if err != nil {
        return 0, err
    }
    defer func() {
        if closeErr := rows.Close(); closeErr != nil {
            err = errors.Join(err, closeErr) // combine primary + close error
        }
    }()

    // use rows ...
    return 0, nil
}
```

`errors.Join` returns `nil` if all inputs are `nil`, and `errors.Is`/`errors.As` check against every error in the joined set. It requires Go 1.20 or later.

## What's idiomatic?

It depends on whether the close error is equally important to the caller or just diagnostic noise:

### Log the close error, return the primary error

Best when the primary error is what the caller should act on and the close failure is secondary operator diagnostics:

```go
defer func() {
    if closeErr := rows.Close(); closeErr != nil {
        if err == nil {
            err = closeErr   // nothing else failed, so surface the close error
        } else {
            log.Printf("failed to close rows: %v", closeErr)
        }
    }
}()
```

### Return only the close error if there's no primary error

If `db.Query` succeeded but `rows.Close()` fails, return `closeErr` so the caller knows cleanup didn't happen:

```go
defer func() {
    if closeErr := rows.Close(); closeErr != nil && err == nil {
        err = closeErr
    }
}()
```

### Combine both errors with `errors.Join` (recommended when both matter)

If the caller genuinely needs to inspect both failures, `errors.Join` is the cleanest approach:

```go
defer func() {
    if closeErr := rows.Close(); closeErr != nil {
        err = errors.Join(err, closeErr)
    }
}()
```

On older Go versions (pre-1.20), `fmt.Errorf` with `%w` only wraps a single error, so you'd need a custom multi-error type instead.

## Rule of thumb

| Situation | Idiomatic choice |
|-----------|-----------------|
| Both errors are independently actionable | `errors.Join(err, closeErr)` |
| Primary operation already failed | Log close error, return original error |
| Primary succeeded, cleanup failed | Return close error |

`getBalance1` uses the `errors.Join` approach because it surfaces both failures to the caller without losing either one.

## Possible ways to wrap an error

| Approach | Preserves chain? | Example | Use case |
|----------|-----------------|---------|----------|
| `fmt.Errorf(..., %w)` | Yes | `fmt.Errorf("read %s: %w", path, err)` | Add context to one error; callers can use `errors.Is` / `errors.As` |
| `errors.Join(...)` (Go 1.20+) | Yes | `errors.Join(err1, err2)` | Combine multiple independent errors into one |
| Custom type with `Unwrap() error` | Yes | `type QueryError struct { Op string; Err error }` | Rich, structured errors callers can inspect with `errors.As` |
| `fmt.Errorf(..., %v)` | No | `fmt.Errorf("failed: %v", err)` | Simple message formatting only; original error is not unwrappable |

### `fmt.Errorf` with `%w` (most common)

```go
err := fmt.Errorf("read %s failed: %w", path, err)
```

### `errors.Join` (Go 1.20+)

```go
err := errors.Join(err1, err2)
```

Returns `nil` if all inputs are `nil`. `errors.Is` and `errors.As` check against any error in the joined set.

#### When to use it

Use `errors.Join` to aggregate **independent, peer-level** errors where the caller genuinely needs to know about every failure. The classic case is deferred cleanup: the main operation failed *and* `Close()` also failed, and both are actionable.

#### When NOT to use it

| Situation | Use instead | Why |
|-----------|-------------|-----|
| You only have **one** error | Return it directly | No aggregation needed |
| You want to add context or a message to **one** error | `fmt.Errorf("...: %w", err)` | `Join` adds no prefix/message; it only collects errors |
| One error **wraps/causes** another (causal chain) | `fmt.Errorf("...: %w", err)` | `Join` treats errors as peers, not cause-and-effect |
| You need a specific wrapper type callers can type-assert | Custom type with `Unwrap() error` | `Join` returns an unexported internal type |

In short: `errors.Join` collects several unrelated errors into one. It does **not** annotate, classify, or add a message to a single error — for that, `fmt.Errorf` with `%w` is still the idiomatic choice.

### Custom error type with `Unwrap()`

```go
type QueryError struct {
    Op  string
    Err error
}

func (e *QueryError) Error() string { return fmt.Sprintf("%s: %v", e.Op, e.Err) }
func (e *QueryError) Unwrap() error { return e.Err }
```

## Run it

```bash
go run main.go
```

A dummy `database/sql` driver is registered so `Query` succeeds but `Close` fails. Output:

```
getBalance1: balance=0, err=close failed  // close error joined with primary error (recommended)
getBalance2: balance=0, err=<nil>         // close error silently discarded
getBalance3: balance=0, err=<nil>         // close error explicitly ignored
getBalance4: balance=0, err=close failed  // close error captured; logged if primary failed
```

This shows the difference between the approaches: `getBalance1` and `getBalance4` surface the close error to the caller. `getBalance1` additionally lets callers use `errors.Is`/`errors.As` against either error in the joined set.

## Key takeaway

Never discard errors from deferred cleanup calls with `defer f()` or `defer func() { _ = f() }()`. Capture the error and decide whether to log it, overwrite the return error, or wrap both together.
