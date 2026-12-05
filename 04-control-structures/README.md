# Chapter 4: Control Structures

Part of **"100 Go Mistakes and How to Avoid Them"** — source code companion to the book ([Manning](https://www.manning.com/books/100-go-mistakes-and-how-to-avoid-them), [100go.co](https://100go.co)).

This directory covers mistakes **30–35**, all about how Go's control-flow constructs behave (and trip people up):

| Mistake | Directory | What it covers |
|---------|-----------|----------------|
| **30** | [`30-range-loop-element-copied/`](./30-range-loop-element-copied) | `range` copies each element into the loop variable, so mutating the variable mutates a copy — not the original slice element |
| **31** | [`31-range-loop-arg-evaluation/`](./31-range-loop-arg-evaluation) | The `range` expression is evaluated **once**, before the loop starts; reassigning it inside the body has no effect |
| **32** | [`32-range-loop-pointers/`](./32-range-loop-pointers) | Taking `&item` in a `range` loop addresses a *copy* of the element, not the element itself |
| **33** | [`33-map-iteration/`](./33-map-iteration) | Adding or deleting keys while ranging over a map is non-deterministic; collect changes first, then apply them |
| **34** | [`34-break/`](./34-break) | A bare `break` inside a `switch` (or `select`) nested in a loop breaks only the inner construct, not the loop — use a labeled `break` |
| **35** | [`35-defer-loop/`](./35-defer-loop) | `defer` inside a loop runs when the enclosing function returns, not at each iteration, so resources pile up until then |

Each subdirectory is a self-contained example with its own `README.md` and runnable `main.go` (except #30 and #31, which split their demos across sub-packages). See the individual READMEs for the mistake, the fix, and how to run each example.

## Running the examples

```bash
# Chapter-level (from this directory)
cd 04-control-structures

# Example: run mistake 34's break demo
cd 34-break && go run main.go

# Example: run mistake 30's value-copy demo
cd 30-range-loop-element-copied/value-copy && go run main.go
```

Every subdirectory is its own `package main`, so `go run main.go` or `go build .` works standalone (no module changes needed beyond the repo root `go.mod`).

## Themes across this chapter

- **Copies are everywhere.** `range` copies slice/array elements and map values into loop variables. To mutate the original, mutate through the index (`s[i]`) or store pointers.
- **Snapshot semantics.** The `range` target expression is evaluated once. Appending to a sliced you're ranging over never extends the iteration; mutating an array variable you're ranging over doesn't change what the loop walks.
- **`break`/`continue` target the innermost construct.** Inside a `switch` or `select` inside a `for`, a bare `break` exits the switch/select, not the loop. Label the loop and `break label` when you mean to leave the loop.
- **`defer` is function-scoped.** A `defer` registered inside a loop body doesn't run until the function returns — use a helper function or an immediately-invoked closure to scope cleanup to each iteration.

## Reference

- [Go spec — For statements](https://go.dev/ref/spec#For_statements)
- [Effective Go — For (range)](https://go.dev/doc/effective_go#for)
- [Go Blog — Go 1.22 loop variable semantics](https://go.dev/blog/loopvar-semantics)

## Navigation

← [Chapter 3: Data types](../03-data-types) | [Chapter 5: Strings](../05-strings) →
