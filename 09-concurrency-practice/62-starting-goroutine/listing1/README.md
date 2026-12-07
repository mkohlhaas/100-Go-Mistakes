# Listing 1 — Starting a goroutine inside a constructor

Part of **100 Go Mistakes**, Chapter 09: Concurrency Practice, Example 62.

## What this example shows

```go
func main() {
	newWorker()

	// Run the application
}

func newWorker() {
	w := worker{}
	go w.run()
}

type worker struct { /* Some resources */ }

func (w worker) run() {}
```

`newWorker()` creates a `worker` and immediately launches `w.run()` in its own goroutine before returning to the caller.

## The problem

Starting a goroutine inside a constructor (or factory function) removes the caller's control over the goroutine's lifecycle:

1. **No control over when work starts.** The goroutine begins running before `newWorker` returns, so the caller can't finish setup (e.g. registering handlers, opening channels) before work begins.
2. **Value receiver = copy semantics.** `run()` has a value receiver (`func (w worker) run()`), so the goroutine operates on a *copy* of the worker. Any state the goroutine mutates is invisible to the caller's instance.
3. **No way to shut down.** There is no `done` channel, `context.Context`, or `Close()` method, so the goroutine can't be stopped and its resources can't be released when the application exits.

## How to fix it

Return the worker from the constructor and let the caller decide when (and whether) to start the goroutine:

```go
func newWorker() *worker {
	return &worker{}
}

func (w *worker) run(ctx context.Context) { ... }

func main() {
	w := newWorker()
	defer w.Close()

	// caller decides when to start work
	go w.run(context.Background())

	// Run the application
}
```

See the sibling listings in this directory for incremental fixes:
- **listing2** — threads a `context.Context` through so the goroutine can be cancelled.
- **listing3** — returns the worker and adds a `Close()` method so the caller owns the lifecycle.
- **listing4** — combines context cancellation with the returned worker so `Close()` can stop the goroutine and wait for it to exit before releasing resources.

## Running

```bash
go run main.go
```

This listing compiles but does nothing observable — it is intended to illustrate the pattern, not to be run as a standalone application.