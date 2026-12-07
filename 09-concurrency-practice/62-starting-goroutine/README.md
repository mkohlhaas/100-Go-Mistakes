# Example 62 — Starting goroutines without considering their lifecycle

Part of **Chapter 09: Concurrency Practice** of [*100 Go Mistakes and How to Avoid Them*](https://www.manning.com/books/100-go-mistakes-and-how-to-avoid-them) by Teiva Harsanyi.

This directory walks through the mistake of starting a goroutine inside a constructor/factory function and then discarding the object, which hands away control of the goroutine's lifecycle. It presents four incremental listings, each building on the previous one:

| Listing | What it shows | Verdict |
|---------|---------------|---------|
| [`listing1/`](./listing1) | `newWatcher()` starts `w.watch()` in a goroutine and returns nothing | ❌ The mistake — the caller loses control; nothing can be stopped or closed |
| [`listing2/`](./listing2) | A `context.Context` is threaded into the goroutine so it can be cancelled | ⚠️ Cancellation works, but the watcher is not returned and has no `close()` |
| [`listing3/`](./listing3) | `newWatcher()` returns the watcher; `main` defers `w.close()` | ⚠️ Ownership + resource cleanup, but no signal to stop the goroutine |
| [`listing4/`](./listing4) | Returned watcher + context cancellation + `close()` waits for the goroutine to exit | ✅ Lifecycle fully managed |

Each listing is a self-contained `package main`. Run any one with:

```bash
go run ./listingN
```

or, from inside a listing folder:

```bash
go run main.go
```

## The core problem

Starting a goroutine inside a constructor removes the caller's control:

1. **No control over when work starts.** The goroutine begins before the constructor returns, so the caller can't finish setup (registering handlers, opening channels, etc.) first.
2. **No way to shut down.** Without a `done` channel, `context.Context`, or `Close()` method, the goroutine can't be stopped and its resources can't be released when the application exits.
3. **The object is discarded.** If nothing is returned, the caller can't even reach the watcher to close it later.

## The fix

Return the object that owns the goroutine and let the caller own its lifetime:

- Give the caller a way to start work (`go w.watch(ctx)`), rather than starting it inside the constructor.
- Thread a `context.Context` into long-running goroutines so cancellation can reach them.
- Provide a `Close()` method that (1) cancels the context, (2) waits for the goroutine to exit (`sync.WaitGroup`), and (3) only then releases resources.
- Call `defer w.close()` in `main` so shutdown is deterministic.

See [`listing4/`](./listing4) for the complete, idiomatic version combining all of these ideas.

## Key takeaways

- Don't start a goroutine inside a constructor and throw the object away — return it so the caller controls its lifecycle.
- Pair the returned object with a `Close()` method and `defer close()` for deterministic resource cleanup.
- Pass a `context.Context` into goroutines so they can be told to stop.
- In `Close()`, cancel first, `Wait()` for the goroutine to finish, then release resources — never free resources a goroutine might still be using.

## Running with the race detector

```bash
go run -race ./listing4
```

## Requirements

- Go 1.22+

## Reference

- [100 Go Mistakes — chapter 9 (concurrency practice)](https://github.com/teivah/100-go-mistakes), mistake #62.
- [`listing4/`](./listing4) is an extension created for this exercise and is **not part of the book's code**; it completes the fix started by book listings 1–3.