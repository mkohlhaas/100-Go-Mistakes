# Range loop argument evaluation — Mistake #31

Examples from *100 Go Mistakes and How to Avoid Them*, mistake **31**:
the expression in a `for ... range` loop is evaluated **once**, before the
loop starts. Reassigning or mutating the range target inside the loop body
does not change what the loop iterates over.

This directory contains three focused examples:

- [`arrays/`](./arrays) — ranging over an array copies it before iteration,
  so mutations to the array during the loop are not reflected in the loop
  variable (unless you range over a pointer to the array).
- [`channels/`](./channels) — the channel expression is evaluated once, so
  reassigning the channel variable inside the loop body has no effect on
  what is being ranged over.
- [`concepts/`](./concepts) — ranging over a slice takes a snapshot of its
  length; appending inside the loop never extends the iteration (unlike a
  C-style `for`, which can loop forever).

## The core rule

```go
for v := range expr { ... }
```

`expr` is evaluated exactly once, before iteration begins. The loop then
walks over that fixed snapshot. Anything you do to `expr` (or to the
variable holding it) inside the body is invisible to the loop.

## How to run

Each subdirectory is a standalone `main` package:

```sh
cd arrays   # or channels / concepts
go run main.go
```

## Related files

- `arrays/main.go` — array copy vs. pointer-to-array ranging
- `channels/main.go` — ineffectual channel reassignment inside `range`
- `concepts/main.go` — slice snapshot vs. infinite C-style loop

## Reference

- [Go spec — For statements with range](https://go.dev/ref/spec#For_statements)
- Example **31** ("range loop argument evaluation") from *100 Go Mistakes and How to Avoid Them*.
