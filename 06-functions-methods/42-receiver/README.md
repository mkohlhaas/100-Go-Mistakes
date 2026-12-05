# 42 — Value vs Pointer Receivers

When you write a method on a struct, you choose whether the receiver is the struct itself (**value**) or a pointer to it (**pointer**). That choice controls whether the method can mutate the original and how callers use it.

## The short rule

| Receiver | Operates on | Can mutate original? |
|----------|-------------|----------------------|
| `func (s MyType) Method()` | A **copy** | ❌ No |
| `func (s *MyType) Method()` | The **original** | ✅ Yes |

If any method mutates the receiver, use a pointer receiver. Otherwise either works — but pick one style and be consistent across all methods of that type.

---

## 1. Value receiver — works on a copy

```go
type Counter struct {
	n int
}

func (c Counter) Value() int {        // value receiver
	return c.n
}

func (c Counter) Increment() {        // value receiver — mutates the COPY only
	c.n++
}

c := Counter{n: 1}
c.Increment()
fmt.Println(c.Value())   // 1 — the increment was lost
```

`Increment` receives a copy of `Counter`, so `c.n++` changes nothing the caller can see.

---

## 2. Pointer receiver — works on the original

```go
func (c *Counter) Increment() {       // pointer receiver
	c.n++
}

c := Counter{n: 1}
c.Increment()
fmt.Println(c.Value())   // 2 — mutation stuck
```

Because `c` is a pointer, `c.n++` modifies the original struct.

---

## 3. Which receiver to choose?

| Situation | Receiver | Why |
|-----------|----------|-----|
| Method needs to **mutate** the struct | `*MyType` | Must work on the original |
| Method is **read-only** | `MyType` or `*MyType` | Both work |
| Struct is **large** (many fields) | `*MyType` | Avoids copying the whole struct on every call |
| You want `nil` to be a valid receiver | `*MyType` | Value receivers panic on `nil`; pointer receivers can check `if c == nil` |

For small read-only structs, value receivers are fine. For anything larger, or if mutation is needed, use pointer receivers.

---

## 4. The consistency rule

Go’s method-set rules make mixing receivers risky:

- A value `T` has access to **value-receiver methods only**.
- A pointer `*T` has access to **both** value and pointer receiver methods.

So if even one method uses a pointer receiver, then only `*T` — not `T` — can satisfy an interface that requires that method.

```go
type Resetter interface {
	Reset()
}

type Counter struct{ n int }

func (c Counter) Value() int { return c.n }       // value receiver
func (c *Counter) Reset() { c.n = 0 }              // pointer receiver

var c Counter
var r  Resetter = &c   // OK: *Counter has both methods
var r2 Resetter = c    // Compile error: Counter (value) lacks Reset()
```

**Guideline:** If one method needs a pointer receiver, make **all** methods of that type pointer receivers. Don’t mix them unless you have a specific reason and understand the interface consequences.

---

## 5. Calling mechanics (Go handles `&` for you)

You usually don’t write `&` at call sites:

```go
c := Counter{}
c.Increment()   // Go automatically takes &c because c is addressable

cp := &Counter{}
cp.Increment()   // works directly
cp.Value()       // works too — Go auto-dereferences
```

The exception: **map elements are not addressable**, so you can’t call a pointer-receiver method on one directly:

**Why.** Go maps are hash tables. When a map grows, its buckets are relocated (evacuated) to new memory, so the runtime cannot hand out a stable address for any element — `&m["key"]` is a compile error for that same reason. A pointer-receiver method needs the address of its receiver, so it cannot be invoked directly on a map element. Value receivers need no address, so they work fine.

```go
m := map[string]Counter{"a": {}}

// m["a"].Increment()  // Compile error: cannot call pointer method on m["a"]
//                     // cannot take address of m["a"]

c := m["a"]           // copy out
c.Increment()         
m["a"] = c            // write the mutated copy back
```

Value-receiver methods work fine on map elements because no address is needed:

```go
m["a"].Value()   // OK
```

---

## Bottom-line rule of thumb

1. Does the method change the struct? → `*MyType`
2. Is the struct big? → `*MyType`
3. Otherwise (small, read-only) → `MyType`
4. **Never mix value and pointer receivers** on the same type unless you understand the interface consequences.
