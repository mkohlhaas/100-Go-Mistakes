# How errgroup works

`errgroup` (`golang.org/x/sync/errgroup`) is a small, well-tested package that combines three things you usually hand-roll when fanning out work to goroutines:

1. **Wait for all goroutines** (like `sync.WaitGroup`)
2. **Propagate the first error** back to the caller
3. **Cancel a context** when the first error occurs, so other goroutines can stop early

Your local repo (`73-errgroup/main.go`) shows exactly the before/after: `handler1` does this manually with `sync.WaitGroup` + a mutex + a `firstErr` variable, while `handler2` replaces all of that with errgroup.

---

## Core API

```go
g, ctx := errgroup.WithContext(parentCtx)

for _, item := range items {
    g.Go(func() error {
        return doWork(ctx, item)   // returns an error
    })
}

if err := g.Wait(); err != nil {
    return nil, err                // first non-nil error wins
}
```

- `g.Go(f)` — spawns a goroutine running `f`, which must return `error`.
- `g.Wait()` — blocks until **all** goroutines finish, then returns the first non-nil error (or `nil`).
- `errgroup.WithContext(ctx)` — returns a `*Group` plus a derived context. If any goroutine returns an error, that derived context is canceled.

---

## How the local example uses it

`handler2` (the errgroup version):

```go
g, ctx := errgroup.WithContext(ctx)

for i, circle := range circles {
    g.Go(func() error {
        result, err := computeCircleArea(ctx, circle)
        if err != nil {
            return err            // first error → cancel ctx, propagate via Wait()
        }
        results[i] = result       // each goroutine writes its own index
        return nil
    })
}

if err := g.Wait(); err != nil {
    return nil, err
}
```

When `"broken"` (radius `-1`) fails, its error is captured, the derived context is canceled, and `g.Wait()` returns `circle "broken" has non-positive radius -1`. The program prints only that error and exits early — no results printed.

---

## Gotchas / things to keep in mind

| Issue | Details |
|-------|---------|
| **Cooperative cancelation** | `ctx` is canceled on first error, but goroutines are *not* forcibly stopped. They must check `ctx.Done()` (or pass `ctx` into context-aware calls) to actually quit early. |
| **`Wait()` waits for all** | Even after the first error, remaining goroutines keep running until they return. `errgroup` short-circuits *reporting*, not execution. |
| **Loop variable capture** | In `g.Go(func() error { ... results[i] ... })`, `i` is captured by closure. Pre-Go 1.22 this reuses the same variable across iterations; Go 1.22+ gives per-iteration variables. |
| **Shared state still needs care** | In the example each goroutine writes to `results[i]`, a distinct index, so no mutex is needed. If goroutines share a counter, map, or append to a slice, you still need synchronization. |
| **First error wins** | Only the first error returned is propagated; later errors are discarded. |

---

## When to use what

- **Plain `sync.WaitGroup`** — when you don't care about errors, or you're not propagating them.
- **`errgroup`** — when fanning out work and you need the first error back plus context cancellation. It's the standard Go replacement for hand-rolled "WaitGroup + mutex + first error" code, exactly as your `handler1` → `handler2` refactor demonstrates.

---

## Run it

```bash
go run .
```

Expected output:

```
handler2 error: circle "broken" has non-positive radius -1
```
