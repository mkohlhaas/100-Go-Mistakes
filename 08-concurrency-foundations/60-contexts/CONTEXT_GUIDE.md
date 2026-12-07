# How `context` works in Go

This guide explains Go's `context` package, using the example in this directory (`main.go`) as reference. The example demonstrates cancellation, timeouts, and request-scoped values correctly (this is Mistake 60 from *100 Go Mistakes*).

---

## 1. What `context` is for

`context.Context` carries three things across API boundaries and between goroutines:

1. **Cancellation signals** — "stop what you're doing" (e.g., an HTTP client disconnected, a user hit Cancel).
2. **Deadlines / timeouts** — "stop by this time" (e.g., a 4-second limit on publishing a flight position).
3. **Request-scoped values** — per-request data passed through middleware and handlers (e.g., "is this host valid?").

It does **not** carry data generically — it's not a replacement for function arguments. It's specifically for cross-cutting concerns that affect the *lifecycle* of an operation.

---

## 2. The `Context` interface

```go
type Context interface {
    Deadline() (deadline time.Time, ok bool)
    Done() <-chan struct{}       // closed when canceled or deadline exceeded
    Err() error                  // Canceled or DeadlineExceeded once Done is closed
    Value(key any) any           // request-scoped value
}
```

The key mechanism is `Done()`: a channel that gets closed when the context is canceled or its deadline passes. Functions that do blocking work select on `<-ctx.Done()` and bail out early by returning `ctx.Err()`.

---

## 3. Creating contexts

| Function | What it does |
|----------|--------------|
| `context.Background()` | The root context — never canceled, no deadline, no values. Use at the top level (main, tests, init). |
| `context.TODO()` | Placeholder when you're not sure which context to use yet. |
| `WithCancel(parent)` | Returns a context + a `cancel` function. Calling `cancel` closes `Done()`. |
| `WithDeadline(parent, t)` | Auto-cancels at time `t`. |
| `WithTimeout(parent, d)` | Convenience wrapper: `WithDeadline(parent, time.Now().Add(d))`. |
| `WithValue(parent, key, val)` | Returns a context carrying a request-scoped value. |

All of these create a **child** of the parent. Cancellation flows downward: if a parent is canceled, all its descendants are canceled too.

---

### `context.TODO()` — the placeholder context

`context.TODO()` returns a non-nil, empty context that is **never canceled**, has **no deadline**, and carries **no values**. It behaves exactly like `context.Background()` at runtime.

The difference is **intent**, not behavior:

| | `context.Background()` | `context.TODO()` |
|---|---|---|
| **Meaning** | "This is the root context." | "I don't know which context to use yet." |
| **Use case** | Top of the call stack (`main`, tests, servers). | Placeholder while refactoring or when a function signature requires a context but you don't have one yet. |
| **Lifecycle** | Permanent root. | Temporary — meant to be replaced. |

Example:

```go
func doSomething() error {
    // We don't have a context yet, but the function we call requires one:
    return doSomethingElse(context.TODO())
}
```

**Important caveats:**

- **Don't leave it in production code permanently.** It signals incomplete work. Static analysis tools (e.g., `staticcheck`) often flag `TODO` contexts so you remember to replace them.
- **Prefer `context.Background()`** if you're at the top of the call stack and genuinely have no parent context.
- It will not cancel, so you're still responsible for passing a proper derived context (via `WithCancel`, `WithTimeout`, etc.) down to any blocking work.

---

## 4. Cancellation propagates down the tree

The example at the bottom of `main.go` shows this clearly:

```go
ctx, cancel := context.WithCancel(context.Background())
ch := make(chan Message)
done := make(chan error, 1)
go func() {
    done <- handler(ctx, ch)
}()
cancel()              // cancels the parent
if err := <-done; err != nil {
    fmt.Println("handler returned:", err) // "context canceled"
}
```

The `handler` goroutine is blocked in a `select`:

```go
func handler(ctx context.Context, ch chan Message) error {
    for {
        select {
        case msg := <-ch:
            _ = msg
        case <-ctx.Done():       // fires when cancel() is called
            return ctx.Err()     // returns "context canceled"
        }
    }
}
```

When `cancel()` is called, `ctx.Done()` closes, the `select` unblocks, and the goroutine exits cleanly instead of leaking.

---

### Values propagate down the tree too

Just like cancellation, values set on a context via `WithValue` are visible to all descendant contexts. A child inherits every value from its parent, grandparent, and so on up the chain.

```go
parent := context.WithValue(context.Background(), isValidHostKey, true)
child, _ := context.WithCancel(parent)
grandchild, _ := context.WithTimeout(child, time.Second)

fmt.Println(grandchild.Value(isValidHostKey)) // true
```

**Key rules:**

1. **Setting is downward** — a child inherits every value from its parent. Setting a value on a child does **not** make it visible to the parent or siblings.
2. **Lookup is upward** — `ctx.Value(key)` starts at `ctx` and walks **up** through parent contexts until it finds the first match. The nearest match wins (shadowing).
3. **Immutable** — you cannot change an existing value in place. Creating `WithValue(parent, key, newVal)` produces a new context that shadows the old value; the parent is unchanged.

Think of it as: values are pushed **down** the tree when contexts are created, but `Value()` pulls **up** the tree when you read them.

Example of shadowing:

```go
ctx1 := context.WithValue(context.Background(), isValidHostKey, true)
ctx2 := context.WithValue(ctx1, isValidHostKey, false) // shadows

fmt.Println(ctx1.Value(isValidHostKey)) // true
fmt.Println(ctx2.Value(isValidHostKey)) // false
```

**No upward propagation:**

```go
child := context.WithValue(parent, isValidHostKey, true)
fmt.Println(parent.Value(isValidHostKey)) // nil — parent doesn't see child's value
```

This is why values are passed *down* the call stack through parameters, never read back up to the caller.

---

## 5. The three patterns in your code

### A) Timeouts (`publishPosition`)

```go
func (h publishHandler) publishPosition(position FlightPosition) error {
    ctx, cancel := context.WithTimeout(context.Background(), publishTimeout) // 4s
    defer cancel()            // releases resources even if we succeed early
    return h.pub.Publish(ctx, position)
}
```

A deadline is set. If `Publish` finishes within 4s, great. If not, `ctx.Done()` closes and `Publish` returns `context.DeadlineExceeded`. The `defer cancel()` is critical — without it, the context (and its timer) leaks until the deadline fires.

The mock vs. slow publisher:

```go
func (m mockPublisher) Publish(ctx context.Context, position FlightPosition) error {
    select {
    case <-time.After(mockWorkDuration):    // 500ms — finishes before 4s deadline
        return nil
    case <-ctx.Done():                      // context canceled/timed out first
        return ctx.Err()
    }
}
```

### B) Request-scoped values (`checkValidHost`)

```go
type key string
const isValidHostKey key = "isValidHost"

func checkValidHost(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        validHost := r.Host == "acme"
        ctx := context.WithValue(r.Context(), isValidHostKey, validHost)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

The HTTP server already provides `r.Context()`, which is canceled when the client disconnects. Middleware wraps it with `WithValue` and passes the enriched context downstream via `r.WithContext(ctx)`.

**Important:** the key is a private `type key string`, not a plain `string`. This prevents collisions with keys from other packages.

### C) Checking `ctx.Done()` in blocking functions

The rule of thumb: **if your function blocks for any meaningful time, include `case <-ctx.Done():` and return `ctx.Err()`**. Otherwise you ignore the caller's request to stop, causing goroutine leaks and held resources.

Typical pattern:

```go
func doWork(ctx context.Context) error {
    for {
        select {
        case <-ctx.Done():
            return ctx.Err() // propagate cancellation/timeout
        default:
            // do a chunk of work
        }
    }
}
```

Or in a `select` with other channels:

```go
select {
case msg := <-ch:
    // process msg
case <-ctx.Done():
    return ctx.Err()
}
```

---

## 6. Best practices (all reflected in this example)

1. **Pass context as the first parameter**, explicitly, through the call stack:
   ```go
   func Publish(ctx context.Context, position FlightPosition) error
   ```
   Don't store it in a struct.

2. **Always call `cancel`** when using `WithCancel`/`WithTimeout`/`WithDeadline`, typically with `defer`.

3. **Use `context.Background()` at the top level** (main, tests); derive children for operations.

4. **Never pass a nil context** — use `context.Background()` or `context.TODO()` if you have nothing else.

5. **Check `ctx.Done()` in any blocking/long-running function** (loops, I/O, channel waits, sleeps).

6. **Use private key types for `WithValue`** and only for request-scoped data that truly needs to cross process boundaries (tracing IDs, auth tokens, etc.). Don't overuse it.

---

## 7. Run it yourself

Since this directory is its own Go module:

```bash
cd /home/schmidh/Gitrepos/100-go-mistakes/08-concurrency-foundations/60-contexts
go mod tidy
go run .
```

Expected output:

```
publishPosition succeeded
slowPublisher timed out: context deadline exceeded
manual cancel returned: context canceled
handler returned: context canceled
```