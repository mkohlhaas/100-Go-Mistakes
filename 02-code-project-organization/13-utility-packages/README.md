# Utility Packages — Mistake #13

This directory demonstrates **Mistake #13** from *100 Go Mistakes*: creating shared
packages with meaningless names like `utils`, `common`, `helpers`, `util`, or `base`.

## The problem

Packages named after *technical categories* ("utility") rather than *domain purpose*
tell callers nothing about what the code does or which feature it serves. They become
dumping grounds for loosely-related helpers, erode cohesion, and produce uninformative
imports.

## The example

This directory contains a single package, `stringset`, which implements a string set
as `map[string]struct{}`:

**`stringset.go`**

```go
package stringset

type Set map[string]struct{}

func New(...string) Set { /* ... */ }

func (s Set) Sort() []string { /* ... */ }
```

The method bodies are stubs (they return zero values) — this file illustrates **package
structure and naming**, not a working data structure.

### Before vs. after

**Bad** — a meaningless `util` package:

```go
set := util.NewStringSet("c", "a", "b")
fmt.Println(util.SortStringSet(set))
```

**Better** — an expressive `stringset` package, with functions:

```go
set := stringset.New("c", "a", "b")
fmt.Println(stringset.Sort(set))
```

**Best** — `stringset` exposes a dedicated type with methods, so the client only
references the package once:

```go
set := stringset.New("c", "a", "b")
fmt.Println(set.Sort())
```

## Rule of thumb

Name packages after **what they do for the business/domain**, not after the fact that
you couldn't think of a better home for the code. Avoid names like `util`, `utils`,
`helpers`, `common`, or `misc`.

If several features share a piece of code, give it a well-scoped, purposeful package
name that reflects that shared domain — or consider putting the related code in the
package/domain that actually uses it.

## Building

This is a Go module. From this directory:

```bash
go build ./...
go vet ./...
```

There are no tests in this example; the code is intentionally a structural stub.