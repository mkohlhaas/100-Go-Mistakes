# Chapter 07 — Error Management

This directory contains examples for mistakes **#48 through #54** from *100 Go Mistakes and How to Avoid Them*, all about Go's error handling model.

Each mistake lives in its own folder with a `main.go` (runnable example) and a `README.md` (explanation of the mistake, the fix, and how to run it):

| Folder | Mistake | Topic |
|--------|---------|-------|
| `48-panic/` | #48 | Using `panic` for routine error handling instead of returning `error` values |
| `49-error-wrapping/` | #49 | Wrapping errors with `%v` instead of `%w`, losing the ability to unwrap/inspect them |
| `50-compare-error-type/` | #50 | Detecting error types with a type switch, which breaks once errors are wrapped |
| `51-comparing-error-value/` | #51 | Comparing errors with `==` instead of using `errors.Is` |
| `52-handling-error-twice/` | #52 | Handling an error more than once (e.g. logging and returning it) |
| `53-not-handling-error/` | #53 | Ignoring returned errors entirely |
| `54-defer-errors/` | #54 | Discarding errors returned by deferred cleanup calls |

## The theme

Go treats errors as values. The idiomatic pattern is:

```go
result, err := doSomething()
if err != nil {
    return err   // or log, retry, wrap with context, etc.
}
```

The mistakes in this chapter all violate that principle in one way or another:

- **#48** replaces ordinary errors with `panic`, making control flow harder to follow.
- **#49–#51** inspect or match errors in ways that break once errors are wrapped (`%v` vs `%w`, type switches, `==` instead of `errors.Is`/`errors.As`).
- **#52** handles the same error more than once, duplicating logic and confusing callers.
- **#53** ignores errors, leading to silent failures and corrupted state.
- **#54** throws away errors from deferred cleanup, hiding resource-release problems.

## Error Wrapping

Error wrapping is a way to add context to an error while still preserving the original error underneath. It lets you annotate errors as they bubble up the call stack without losing the ability to check what actually went wrong.

### `fmt.Errorf` with `%w` (Go 1.13+)

Use `%w` instead of `%v` or `%s` when formatting an error into a new error:

```go
func readConfig(path string) error {
    f, err := os.Open(path)
    if err != nil {
        // wrap: adds context, keeps the original error
        return fmt.Errorf("open config %q: %w", path, err)
    }
    defer f.Close()
    // ...
}
```

`%w` returns an error that supports unwrapping, so callers can still reach the original error.

### Inspecting wrapped errors

- **`errors.Is(err, target)`** — walks the chain and reports whether `err` matches `target` anywhere:

```go
if errors.Is(err, os.ErrNotExist) {
    // the original error was "file not exist", even if wrapped
}
```

- **`errors.As(err, &target)`** — finds the first error in the chain that matches `target`'s type and sets it:

```go
var pathErr *os.PathError
if errors.As(err, &pathErr) {
    fmt.Println(pathErr.Path) // the path that failed
}
```

- **`errors.Unwrap(err)`** — returns the next error in the chain (one level only).

### Why bother?

Without wrapping, you'd lose information:

```go
// BAD: context is lost
return fmt.Errorf("open config %q: %v", path, err)
// now callers can't do errors.Is(err, os.ErrNotExist)
```

With wrapping, you get both:
1. A useful message at each layer ("open config ...", "load settings ...", "startup failed ...")
2. The ability to programmatically detect specific root causes (`os.ErrNotExist`, a custom sentinel, a typed error, etc.)

### Older Go (< 1.13)

Before `%w` existed, people used custom types with an `Unwrap() error` method, or just `%v` and accepted that the original error was unreachable. If you're maintaining old code, look for `Unwrap()` methods — that's the same mechanism under the hood.

### Key takeaway

Always use `%w` (not `%v`) when wrapping errors with `fmt.Errorf`, and ensure custom wrapper types implement `Unwrap() error`, so the error chain remains inspectable. See mistake **#49** (`49-error-wrapping/`) for the concrete example.

## Running the examples

Each subdirectory is a standalone Go module-free program. Run any one with:

```sh
cd 48-panic
go run main.go
```

(Replace `48-panic` with whichever mistake you want to try.)

## Further reading

- The [Go blog post on error handling](https://go.dev/blog/go1.13-errors) covers `errors.Is`, `errors.As`, `errors.Unwrap`, and `%w`.
- *100 Go Mistakes and How to Avoid Them*, Chapter 7: Error Management.
