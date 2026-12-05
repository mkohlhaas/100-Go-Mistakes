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
