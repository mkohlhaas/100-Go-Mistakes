# Chapter 10 — Standard Library

Source code of [*100 Go Mistakes and How to Avoid Them*](https://www.manning.com/books/100-go-mistakes-and-how-to-avoid-them), Chapter 10: **Standard Library**.

Read online: [100go.co](https://100go.co).

This directory covers common mistakes when working with Go's standard library, including time handling, JSON, SQL, HTTP clients/servers, and resource cleanup. Each subdirectory is a self-contained example demonstrating one mistake and its fix.

## Contents

| Directory | Mistake | Topic |
|-----------|---------|-------|
| `75-wrong-time-duration` | 75 | `time.Duration` is nanoseconds — never pass a bare integer where a duration is expected |
| `76-time-after` | 76 | `time.After` leaks a timer on every iteration of a loop |
| `77-json-handling` | 77 | JSON pitfalls: `map[string]any` decodes numbers to `float64`, embedded `time.Time` marshaling, monotonic clock and `Truncate(0)` |
| `78-sql` | 78 | SQL pitfalls: NULL handling, prepared statements, `Rows` iteration and errors, `sql.Open` |
| `79-closing-resources` | 79 | Forgetting to close resources: HTTP bodies, OS files, and `sql.Rows` |
| `80-http-return` | 80 | Forgetting to `return` after `http.Error` in a handler |
| `81-default-http-client-server` | 81 | Default HTTP client and server have no timeouts — configure them explicitly |

### Sub-structure

* `77-json-handling/` — `map-any/`, `monotonic-clock/`, `type-embedding/`
* `78-sql/` — `null-values/`, `prepared-statements/`, `rows-iterations-errors/`, `sql-open/`
* `79-closing-resources/` — `http/`, `os-file/`, `sql-rows/`
* `81-default-http-client-server/` — `client/`, `server/`

## Running the examples

Each subdirectory is its own Go module-friendly package under the parent module:

```bash
cd /home/schmidh/Gitrepos/100-go-mistakes/10-standard-lib
```

Run a single example (where applicable):

```bash
cd 75-wrong-time-duration
go run main.go
```

Run tests where present:

```bash
cd 80-http-return
go test -v
```

See each subdirectory's own `README.md` for the mistake description, the fix, and how to run it.

## Book context

This is part of the [100 Go Mistakes](https://100go.co) repository. Chapter 10 covers mistakes **75 through 81**. The parent README lives at `../README.md`.
