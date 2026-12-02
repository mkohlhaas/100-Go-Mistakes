# 09 — Generics

This sample is from Chapter 2 ("Code Project Organization"), Mistake #9 of *100 Go Mistakes* by Teiva Harsanyi.

## What it demonstrates

It contrasts the pre-generics approach (`any` / `interface{}` with a type switch) with Go 1.18+ generics for writing type-safe algorithms and data structures that work across multiple types.

### The mistake — `getKeys(m any)`

Before generics, extracting map keys required an `any` parameter and a manual type switch:

```go
func getKeys(m any) ([]any, error) {
	switch t := m.(type) {
	default:
		return nil, fmt.Errorf("unknown type: %T", t)
	case map[string]int:
		var keys []any
		for k := range t {
			keys = append(keys, k)
		}
		return keys, nil
	case map[int]string:
		// ...
	}
	return nil, nil
}
```

Problems:
- **Not scalable** — you must add a new `case` for every map key/value type.
- **Loss of type safety** — returns `[]any`, forcing callers to type-assert again.
- **Boilerplate** — the same loop logic is repeated per type.

### The generics fix — `getKeysGenerics`

```go
func getKeysGenerics[K comparable, V any](m map[K]V) []K {
	var keys []K
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
```

One function handles **any** map type:
- `K comparable` — keys must be comparable (a requirement for map keys).
- `V any` — values are unconstrained.
- Returns `[]K`, preserving type safety — no type assertions needed at the call site.

> Map iteration order in Go is randomized, so the order of keys returned by `getKeysGenerics` (or any map traversal) is not guaranteed to be stable across runs.

### Custom constraints — `customConstraint`

```go
type customConstraint interface {
	~int | ~string
}

func getKeysWithConstraint[K customConstraint, V any](m map[K]V) []K {
	var keys []K
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
```

Shows Go's union (`|`) and underlying-type (`~`) operators to constrain a type parameter to a specific set of types, including named types whose underlying type is `int` or `string`. `getKeysWithConstraint` accepts any map whose key type satisfies `customConstraint` (e.g. a named `MyInt` type), and returns keys of that same key type.

### Built-in interfaces and constraints

Go ships with only three predeclared names in this space:

| Name | Kind | What it means | Where it can be used |
|------|------|---------------|---------------------|
| `any` | Interface | Alias for `interface{}` — accepts any type | Variable types, parameters, return values, type parameters |
| `error` | Interface | `interface{ Error() string }` | Return values, variable types, type parameters |
| `comparable` | Constraint | Types that support `==` and `!=` | Type parameter lists only (`[T comparable]`) |

Important distinctions:

- `any` and `error` are regular interfaces — you can assign values to them: `var x any = 5`.
- `comparable` is a **constraint**, not a regular interface. You **cannot** write `var x comparable = 5` — it only appears inside type parameter brackets, like `[K comparable]`.
- Everything else (`io.Reader`, `fmt.Stringer`, `sort.Interface`, `http.Handler`, …) lives in standard-library packages, not in the builtin namespace.

### External constraints — `golang.org/x/exp/constraints`

Go’s standard library does not ship a `constraints` package. The commonly used external one is `golang.org/x/exp/constraints`, which provides reusable constraints:

| Constraint | Covers |
|------------|--------|
| `Ordered` | All integer types, float types, and `string` — anything usable with `<`, `<=`, `>`, `>=` |
| `Signed` | Signed integers (`~int`, `~int8`, `~int16`, `~int32`, `~int64`) |
| `Unsigned` | Unsigned integers (`~uint`, `~uint8`, …, `~uint64`, `~uintptr`) |
| `Integer` | `Signed \| Unsigned` — all integer types |
| `Float` | `~float32`, `~float64` |
| `Complex` | `~complex64`, `~complex128` |

```go
import "golang.org/x/exp/constraints"

func Min[T constraints.Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}
```

### Generic structs and methods — `Node[T]`

```go
type Node[T any] struct {
	Val  T
	next *Node[T]
}

func (n *Node[T]) Add(next *Node[T]) { n.next = next }
```

A generic linked-list node where the value type is a type parameter, including a generic method.

### Generics + interfaces — `SliceFn[T]` (old style)

```go
type SliceFn[T any] struct {
	S       []T
	Compare func(T, T) bool
}

func (s SliceFn[T]) Len() int           { return len(s.S) }
func (s SliceFn[T]) Less(i, j int) bool { return s.Compare(s.S[i], s.S[j]) }
func (s SliceFn[T]) Swap(i, j int)      { s.S[i], s.S[j] = s.S[j], s.S[i] }
```

A generic type satisfying `sort.Interface` by injecting a comparison function. In `main`, it sorts a `[]int` via `sort.Sort`.

> ⚠️ This `sort.Interface` pattern (pre-Go 1.21) is now obsolete. It requires a wrapper type plus `Len`/`Less`/`Swap` boilerplate, and `Less` returns a `bool`. It is kept in `main.go` only as a reference.

### Modern sorting — the `slices` package (Go 1.21+)

```go
import "slices"

nums := []int{3, 2, 1}
slices.Sort(nums)                       // int is comparable — no comparator needed
// [1 2 3]

more := []int{3, 2, 1}
slices.SortFunc(more, func(a, b int) int {  // cmp-style: -1/0/+1
	if a < b { return -1 }
	if a > b { return 1 }
	return 0
})
// [1 2 3]
```

No wrapper type, no `Len`/`Less`/`Swap` methods, and no interface to satisfy. `slices.Sort` works for any comparable type, while `slices.SortFunc` takes a comparator returning `-1`/`0`/`+1` (unlike `sort.Interface.Less`, which returns a `bool`).

## Bottom line

Prefer generics over `interface{}` / `any` when you write algorithms or data structures that should work across multiple types. Generics give you type safety, less boilerplate, and no runtime type assertions — while still allowing custom constraints and composition with interfaces.

## Files

- `main.go` — the mistake (`getKeys` with `any` + type switch), the generics fix (`getKeysGenerics`), a custom constraint (`customConstraint` / `getKeysWithConstraint`), a generic `Node[T]`, the obsolete `sort.Interface` wrapper (`SliceFn[T]`), and modern `slices` sorting.

## Run it

```sh
go run main.go
```

The program prints several labeled sections, one per feature. Example output:

```
--- OLD: sort.Interface ---
[1 2 3]
--- NEW: slices.Sort (comparable) ---
[1 2 3]
--- NEW: slices.SortFunc (comparator) ---
[1 2 3]
--- NEW: slices.Sort on strings ---
[a b c]
--- GENERICS: getKeys (any) ---
[a b] <nil>
unknown type: int
--- GENERICS: getKeysGenerics ---
[y x]
[1 2]
--- MAP iteration order is randomized ---
[a b c d e]
...
--- GENERICS: getKeysWithConstraint ---
[1 2]
--- GENERICS: Node[T] ---
10 20
--- MODERN: sortModernInts ---
[1 2 3]
--- MODERN: sortModernFunc ---
[1 2 3]
```

Map key order varies between runs because Go randomizes map iteration.