# 61 - Inappropriate Context

This directory contains a Go snippet demonstrating **Mistake 61: using an inappropriate `context.Context` when spawning goroutines that outlive an HTTP request** (from *100 Go Mistakes and How to Avoid Them*).

## Problem

When an HTTP handler spawns a background goroutine, the context passed to that goroutine decides:

- whether the goroutine keeps running after the handler returns,
- whether request-scoped values (tracing IDs, user info, …) are still available,
- whether the server cancels the work when the client disconnects.

## What happens when the request ends

`ctx.Done()` is closed when the context is cancelled, so `<-ctx.Done()` fires and the function returns early — it stops, it doesn't keep going.

`r.Context()` is cancelled when **either** the client disconnects **or** the handler returns — whichever happens first. Once cancelled, any goroutine using it stops too.

`doSomeTask` runs synchronously inside the handler and always receives `r.Context()`, so it stops early in all three handlers when the request ends or the client disconnects.

`publish` runs in the background goroutine, and its fate depends on which context it receives:

| Handler | Context passed to `publish` | Request ends or client disconnects |
|---|---|---|
| `handler1` | `r.Context()` | Stops early — `r.Context()` is cancelled, so `publish` is killed mid-flight |
| `handler2` | `context.Background()` | Keeps going — `context.Background()` is never cancelled |
| `handler3` | `detach` wrapper | Keeps going — `detach.Done()` returns `nil`, so `ctx.Done()` never fires |

This is the mistake: `handler1` ties background work to `r.Context()`, so even work that *must* complete (sending a notification, persisting an event) gets killed when the request ends or the client disconnects.

> **Note:** You cannot reliably observe this just by running the application. Whether you see the `log.Printf("published: ...")` line for `handler1` depends on timing — if the client disconnects or the handler returns before `publish` finishes (~200ms), the goroutine is killed mid-flight and you won't see it; otherwise you might. The difference between the handlers is visible in the source code (which context each passes to `publish`), not in the runtime output.

## Handlers

- `handler1` — spawns the goroutine with `r.Context()` (the request context). The server cancels this context when the request finishes, so work started in the goroutine can be cancelled mid-flight.
- `handler2` — spawns the goroutine with `context.Background()`. The work outlives the request, but every request-scoped value, deadline, and cancellation signal is lost.
- `handler3` — spawns the goroutine with a `detach` wrapper: a custom `context.Context` that never gets cancelled (its `Done()` channel is `nil`) but still forwards `Value` lookups to the original request context. The work outlives the request while keeping request-scoped values.

## Structure

- `main.go` — main package with the three handlers plus a `main()` that starts an HTTP server on `:8080` and shuts down gracefully on `SIGINT`/`SIGTERM`.

## How to run

```bash
go run .
```

Then hit the endpoints:

```bash
curl http://localhost:8080/handler1
curl http://localhost:8080/handler2
curl http://localhost:8080/handler3
```

Stop the server with `Ctrl+C`.

## What this code demonstrates

| Handler | Context passed to goroutine | Outlives request? | Keeps request-scoped values? | Cancellable with request? | Appropriateness |
|---|---|---|---|---|---|
| `handler1` | `r.Context()` | No | Yes | Yes | ✅ Correct for request-scoped work only |
| `handler2` | `context.Background()` | Yes | No | No | ❌ Inappropriate — loses request-scoped values |
| `handler3` | `detach` wrapper | Yes | Yes | No | ✅ Recommended fix |

The icons rate whether each handler is appropriate, not whether outliving is inherently good or bad. The factual columns (Outlives request?, Keeps values?, Cancellable?) just describe behavior — read them without judgment.

`handler1` is correct when the work exists to serve the request (e.g. warming a cache just for this response). Cancelling when the client disconnects is required, not optional — that's the purpose of `context.Context`. It becomes the "inappropriate context" mistake only when the work *must* outlive the request regardless of disconnect (e.g. sending a notification or persisting an event), because `r.Context()` is cancelled when the request ends and kills the goroutine mid-flight.

`handler2` outlives the request but drops every request-scoped value, deadline, and cancellation signal — inappropriate if you need any of those.

`handler3` is the fix: its `Done()` channel is `nil`, so the work is intentionally *not* cancelled with the request, while still forwarding `Value` lookups to the original request context.

## Guidance

- Don't pass `r.Context()` to background goroutines that must outlive the HTTP request — the server cancels it when the request finishes.
- Don't blindly use `context.Background()` in request handlers — you lose tracing, deadlines, and request-scoped values.
- If background work needs to outlive the request but still carry request-scoped values, detach cancellation from the context while forwarding `Value` (as `handler3`'s `detach` wrapper does — `detach` is itself a form of dedicated service context), or create a separate service context entirely.

## Related

Part of the [100 Go Mistakes](https://github.com/teivah/100-go-mistakes) series — mistake 61: inappropriate context.
