# Comparing Values — Runtime Comparability Demo

This demo shows how to **query whether a Go type is comparable at runtime**
using `reflect.Type.Comparable()` (available since Go 1.18).

## What it shows

- Which built-in types are comparable with `==` / `!=`
- Which are not (slices, maps, functions, and structs containing any of them)
- The interface trap: `reflect.Type.Comparable()` on an `interface{}` reports
  `true`, but comparing two `any` values whose **dynamic** type isn't comparable
  **panics at runtime** instead of returning `false`. The `isComparable` helper
  unwraps the interface to check the concrete value stored inside.

## Run it

```bash
go run .
```

Expected output:

```
=== Comparable types ===
int                                     Comparable=true   Kind=int
string                                  Comparable=true   Kind=string
bool                                    Comparable=true   Kind=bool
ptr                                     Comparable=true   Kind=ptr
chan                                    Comparable=true   Kind=chan
array [3]int                            Comparable=true   Kind=array
struct (comparable)                     Comparable=true   Kind=struct
interface holding int                   Comparable=true   Kind=int

=== Non-comparable types ===
slice                                   Comparable=false  Kind=slice
map                                     Comparable=false  Kind=map
func                                    Comparable=false  Kind=func
struct w/ slice field                   Comparable=false  Kind=struct
struct w/ map field                     Comparable=false  Kind=struct
struct w/ func field                    Comparable=false  Kind=struct

=== isComparable (dynamic type check) ===
any(3): true
any([]int{1}): false
nil interface: true
```

## Note on `any(...)` syntax

`any(3)` and `any([]int{1})` are **type conversions, not casts**. Go has no
C-style cast syntax like `(int)x`. Instead `T(v)` converts a value `v` to type
`T`.

- `any` is a built-in alias for `interface{}` (since Go 1.18).
- `any(3)` wraps the value `3` in an interface box whose dynamic type is `int`.
- `any([]int{1})` wraps a slice in an interface box whose dynamic type is `[]int`.

This is different from a **type assertion**, which inspects the dynamic type at
runtime:

```go
v := any(3)
i, ok := v.(int)   // type assertion: i == 3, ok == true
```

A conversion like `any(3)` just packages the value into an interface; it never
fails and doesn't inspect anything at runtime.

## Key takeaway

Use `reflect.Type.Comparable()` to check whether a type supports `==`. For
interface values, inspect the concrete dynamic type first — otherwise comparing
two `any` holding non-comparable types panics rather than returning `false`. For
actual deep equality of non-comparable values, use `reflect.DeepEqual` or an
explicit equality method (see `../main.go`).
