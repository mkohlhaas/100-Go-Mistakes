# Listing 4 — Cancel the goroutine, then close the worker

⚠️ **Note:** This listing was created as part of this exercise and is **not part of the book code** from *100 Go Mistakes*. It is an extension of the book's listings 1–3 that completes the goroutine-lifecycle fix.

This example illustrates the idea behind **mistake #62** ("Starting goroutines without considering
their lifecycle") from *100 Go Mistakes* (chapter 09 — Concurrency practice).

## What this example shows

```go
package main

import (
	"context"
	"sync"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	w := newWorker(ctx)
	defer w.Close()

	// Run the application
}

type worker struct {
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup
	/* Some resources */
}

func newWorker(ctx context.Context) *worker {
	ctx, cancel := context.WithCancel(ctx)
	w := &worker{
		ctx:    ctx,
		cancel: cancel,
	}
	w.wg.Add(1)
	go w.run()
	return w
}

func (w *worker) run() {
	defer w.wg.Done()

	// Do work until the context is cancelled.
	<-w.ctx.Done()
}

func (w *worker) Close() {
	// 1. Ask the goroutine to stop.
	w.cancel()
	// 2. Wait for it to actually exit before releasing resources.
	w.wg.Wait()
	// 3. Close the resources.
}
```

`Close()` performs an ordered shutdown:

1. `w.cancel()` signals the goroutine via `ctx.Done()`.
2. `w.wg.Wait()` blocks until the goroutine has actually exited.
3. The worker's resources are closed, safe in the knowledge that no goroutine
   is still using them.

## The handoff

| Goroutine | Role | Blocked on |
|-----------|------|------------|
| **main goroutine** | Owns the worker, drives shutdown | `wg.Wait()` until `run()` exits |
| **worker goroutine** (`run()`) | Does background work until told to stop | `<-w.ctx.Done()` |

The key guarantee: `main` never releases resources until the worker goroutine has
finished. `w.cancel()` unblocks `run()`, `run()` signals `Done()`, and only then
does `wg.Wait()` return so `close()` can safely tear down resources.

## How it relates to the other listings

| Listing | Approach | Status |
|---------|----------|--------|
| `listing1/` | Goroutine started inside the constructor; nothing returned; no cleanup | ❌ The mistake — the worker can never be stopped or closed |
| `listing2/` | `context.Context` passed into the goroutine for cancellation | ⚠️ Cancellation works, but the worker is not returned and its resources have no explicit `Close` |
| `listing3/` | Worker returned from the constructor; closed with `defer w.Close()` | ⚠️ Ownership + resource cleanup, but no way to stop the goroutine |
| `listing4/` (this directory) | Returned worker + context cancellation + `Close()` waits for exit | ✅ Lifecycle fully managed |

Listing 4 is the complete, idiomatic fix: the caller owns the worker, can
cancel its work, waits for the goroutine to finish, and then releases
resources — all deterministically via `defer w.Close()`.

## Run it

```bash
go run main.go
```

The program does no observable work — it is a skeleton illustrating the
goroutine-lifecycle pattern.

## Key takeaways

- Return the object that owns the goroutine; let the caller decide its
  lifetime with `defer Close()`.
- Pass a `context.Context` into long-running goroutines so cancellation can
  reach them.
- In `Close()`, cancel first, `Wait()` for the goroutine to exit, then release
  resources — never free resources a goroutine might still be using.
