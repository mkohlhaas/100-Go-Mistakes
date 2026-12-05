# Chapter 6 — Functions & Methods

This directory accompanies **chapter 6 — Functions & Methods** of *100 Go Mistakes and How to Avoid Them*. It contains runnable Go examples (mistake + fix) for six mistakes, numbered 42–47:

| # | Mistake | Directory | What it covers |
|---|---------|-----------|----------------|
| 42 | Value vs. pointer receivers | [`42-receiver/`](42-receiver/) | When a method mutates the original, when it works on a copy, method-set rules, consistency, and the map-element addressability gotcha. |
| 43 | Named result parameters | [`43-named-result-parameters/`](43-named-result-parameters/) | Named return values, naked (`bare`) returns, re-slicing buffers, and the shadowing pitfall that can make a named result keep its zero value. |
| 44 | Side effects with named result parameters | [`44-side-effects-named-result-parameters/`](44-side-effects-named-result-parameters/) | Named results are ordinary variables — discarding `ctx.Err()` instead of assigning to the named `err` silently swallows errors; use `=` not `:=` to update a named result. |
| 45 | Nil receiver / typed nil error | [`45-nil-receiver/`](45-nil-receiver/) | Returning a typed nil `*MultiError` as an `error` interface makes the interface non-nil, so every `err != nil` check passes. Always return untyped `nil` when there is nothing to report. |
| 46 | Function input | [`46-function-input/`](46-function-input/) | Accept `io.Reader` instead of filenames or `*os.File` — it is more flexible, testable, and leaves the caller in control of opening/closing. Accept interfaces, return structs. |
| 47 | Defer evaluation | [`47-defer-evaluation/`](47-defer-evaluation/) | `defer` evaluates its arguments at defer time, not at execution time. Value arguments snapshot the current value; pointer receivers/arguments and closures read the latest value. |

## How to run

Each example is a small `main` package you can run with:

```bash
go run ./42-receiver/value
go run ./43-named-result-parameters
go run ./44-side-effects-named-result-parameters
go run ./45-nil-receiver
go run ./46-function-input
go run ./47-defer-evaluation/args
go run ./47-defer-evaluation/receiver/pointer
go run ./47-defer-evaluation/receiver/value
```

Run the linter and tests where present:

```bash
go vet ./...
go test ./...
```

## Where the mistakes come from

These examples are adapted from *100 Go Mistakes and How to Avoid Them* (Manning). Each subdirectory has its own README with the mistake, the fix, and a "rules of thumb" summary specific to that mistake.

## Repository layout

This is one chapter of a larger repo working through the book:

```
06-functions-methods/   <- this directory (chapter 6)
02-code-project-organization/
03-data-types/
04-control-structures/
05-strings/
07-error-management/
...
```

See the [root README](../README.md) for the full book overview.