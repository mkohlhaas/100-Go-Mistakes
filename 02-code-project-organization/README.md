# Chapter 2 — Code Project Organization

Source examples for **Chapter 2 ("Code Project Organization")** of [*100 Go Mistakes and How to Avoid Them*](https://www.manning.com/books/100-go-mistakes-and-how-to-avoid-them) by Teiva Harsanyi.

Read online: [100go.co](https://100go.co).

This chapter covers mistakes that show up when you structure Go code — at the package level, across packages, and in API design. Each subdirectory is a **standalone Go module** with its own `go.mod`, `main.go`, and `README.md`, so you can run each example in isolation.

## Contents

| Directory | Mistake | What it demonstrates |
|-----------|---------|----------------------|
| `01-variable-shadowing` | Variable shadowing | `:=` inside an `if`/`else` branch creates new variables scoped to that branch, leaving the outer variable untouched (and nil). Declaring outside and assigning with `=` fixes it. |
| `02-nested-code` | Deeply nested code | Heavy nesting hurts readability and makes error handling awkward. Flatten with early returns and guard clauses. |
| `03-init-functions` | Init functions | `init()` runs hidden side effects at import time, can't report errors, has fragile ordering, and is hard to test. Prefer an explicit constructor that returns an error. |
| `05-interface-pollution` | Interface pollution | Large "kitchen-sink" interfaces force implementers to write unused methods and leak behavior to callers. Keep interfaces small, focused, and consumer-driven. |
| `06-interface-producer` | Interface producer | The producer defines and exports a monolithic interface instead of letting consumers define their own small interfaces close to where they're used. |
| `08-any` | Misusing `any` | `any` (`interface{}`) throws away type safety. Use concrete types or generics so the compiler catches mismatches instead of runtime assertions. |
| `09-generics` | Pre-generics workarounds | Before Go 1.18, type-safe generic code needed `any` plus type switches. Generics let you write type-safe algorithms and data structures across multiple types. |
| `10-type-embedding` | Type embedding | Embedding promotes fields and methods onto the outer type, which can leak internals into your public API (e.g. embedding `sync.Mutex`). Compose deliberately. |
| `11-functional-options` | Functional options vs. builders | A Java-style mutable builder with a separate `Build()` step is unidiomatic in Go. Prefer variadic functional options (`...Option`). |
| `13-utility-packages` | Utility packages | Packages named `utils`, `common`, `helpers`, etc. tell callers nothing and become dumping grounds. Name packages after their domain purpose instead. |

## How to run

Each subdirectory is its own module, so run from inside the one you want:

```bash
cd 02-code-project-organization/01-variable-shadowing
go vet ./...
go run .
```

The subdirectory READMEs explain the bug and the fix for each example in detail, with before/after code listings.

## Related chapters

This repository is organized by chapter:

- `03-data-types` — Data Types
- `04-control-structures` — Control Structures
- `05-strings` — Strings
- `06-functions-methods` — Functions and Methods
- `07-error-management` — Error Management
- `08-concurrency-foundations` — Concurrency Foundations
- `09-concurrency-practice` — Concurrency Practice
- `10-standard-lib` — Standard Library
- `11-testing` — Testing
- `12-optimizations` — Optimizations

See the [root README](../README.md) for the full project overview.
