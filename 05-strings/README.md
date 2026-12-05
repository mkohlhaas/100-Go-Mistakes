# Strings — Chapter 5: *100 Go Mistakes and How to Avoid Them*

This directory contains Go examples illustrating common mistakes when working
with strings, along with the idiomatic fixes. It covers **mistakes 36 through 41**
from the book.

Each subdirectory is a self-contained `package main` with its own `main.go` and
README explaining the mistake, the fix, and how to run it.

## Contents

| Directory | Mistake | What it covers |
|-----------|---------|----------------|
| `36-rune/` | #36 — Confusing bytes and runes | `len(s)` counts bytes, not runes. Use `utf8.RuneCountInString`, `range`, or `[]rune` to work with characters. |
| `37-string-iteration/` | #37 — Iterating over strings the wrong way | Indexing a string with `s[i]` gives a byte, not a character. Range over strings to decode UTF-8 runes, or convert to `[]rune` for rune-based indexing. |
| `38-trim/` | `strings.Trim` vs `TrimSuffix`/`TrimPrefix` | `Trim`/`TrimLeft`/`TrimRight` treat the argument as a *cutset* (a set of characters), not a substring. Use `TrimSuffix`/`TrimPrefix` to remove an exact substring once. |
| `39-string-concat/` | #39 — Building strings by repeated `+=` | `s += value` in a loop is O(n²) because strings are immutable. Use `strings.Builder`, and `sb.Grow(total)` when you know the final size up front. |
| `40-string-conversion/` | #40 — Round-tripping between `string` and `[]byte` | Converting `[]byte` → `string` → `[]byte` copies twice. Stay in `[]byte` land with `bytes.TrimSpace` and friends until you actually need a string. |
| `41-substring-memory-leak/` | #41 — Substring memory leak | Slicing a string shares the underlying array, so `log[:36]` keeps the whole `log` alive. Use `strings.Clone` (or `string([]byte(...))`) to force a copy. |

## Prerequisites

- **Go 1.27+** (see root `go.mod`)
- `strings.Clone` (used in `41-substring-memory-leak/`) requires Go 1.17+

## How to run

Each example is a standalone `main` package. From any subdirectory:

```bash
go run main.go
```

For `41-substring-memory-leak/`:

```bash
go run .
```

For the string-concat benchmarks in `39-string-concat/`:

```bash
go test -bench=. -benchmem -run=^$ .
```

## Key takeaways

- **Go strings are read-only byte slices.** `len(s)` and indexing `s[i]` operate on bytes, not characters.
- **UTF-8 runes can be 1–4 bytes.** Count and index runes with `range`, `utf8.RuneCountInString`, or `[]rune` — never by byte offset.
- **Don't build strings with `+=` in a loop.** Use `strings.Builder`.
- **Avoid `string` ↔ `[]byte` round-trips.** Keep data as `[]byte` as long as possible.
- **Substrings share memory.** `s[:n]` keeps the whole source alive; use `strings.Clone` to detach when needed.

## Reference

These examples are based on *100 Go Mistakes and How to Avoid Them* by Teiva Harsanyi (Manning). See the per-directory READMEs for links to the relevant book mistakes and the Go standard-library docs (`unicode/utf8`, `strings`, `bytes`).