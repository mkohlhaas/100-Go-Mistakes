# 26-slice-memory-leak — Holding onto small slices of big arrays

This code demonstrates **mistake #26 from "100 Go Mistakes":** reslicing a Go slice never copies data and never shrinks the underlying allocation. It only creates a new slice header pointing at the same backing array. If you hold onto a small sub-slice of a large slice — or of a slice of large pointers — you unintentionally keep the **entire backing array** (and everything it references) alive in memory.

## The core idea

A Go slice header is just three fields:

```go
type sliceHeader struct {
    ptr unsafe.Pointer // points at the backing array
    len int
    cap int
}
```

`slice[low:high]` builds a new header over the **same** backing array. Nothing is copied, nothing is freed. As long as *any* slice derived from that array is reachable, the GC treats the whole array as reachable — even if your code only ever reads the first few bytes.

A 5-byte slice can therefore pin a 1 MB buffer. A 2-element slice can pin a 1 GB slice of 1 MB byte slices. The leak grows with the *capacity* of the original array, not the *length* of the slice you keep.

## What's in this directory

| Example | What it shows | Fix |
|---------|---------------|-----|
| `capacity-leak/` | A 5-byte slice taken from 1 MB messages pins every 1 MB buffer indefinitely. | Copy only the bytes you need into a new slice. |
| `slice-pointers/` | Keeping 2 of 1,000 elements (each holding 1 MB) via `foos[:2]` pins ~1 GB. | Copy the needed elements, or nil out the references you drop before reslicing. |

### `capacity-leak/` — reslicing a byte buffer

`getMessageType(msg []byte) []byte` returns `msg[:5]` — just the message type — but that slice shares the original 1 MB backing array. Storing those 5-byte slices keeps every 1 MB message buffer alive. GC cannot reclaim anything even after a full collection.

`getMessageTypeWithCopy` allocates a fresh 5-byte slice and copies the data, breaking the shared backing array so the 1 MB buffers can be collected.

### `slice-pointers/` — reslicing a slice of large pointers

`makeFooSlice()` builds 1,000 `Foo` values, each owning a 1 MB `[]byte` (~1 GB total). Three approaches keep only the first two elements:

1. `keepFirstTwoElementsOnly` — `foos[:2]`. Reslice shares the backing array; all 1,000 byte slices stay reachable → **leaks ~1 GB**.
2. `keepFirstTwoElementsOnlyCopy` — copies the first two `Foo` values into a new slice → original backing array is freed by GC.
3. `keepFirstTwoElementsOnlyMarkNil` — nils out `v` on elements 2–999 before reslicing → the unused byte slices become unreachable and are collected.

See each subdirectory's README for full details and sample output.

## The fix

When you extract a small portion of a large buffer and intend to keep it beyond the original buffer's lifetime:

1. **Copy** the data you need into a new slice (preferred).
2. Or **nil out** the references you no longer need before reslicing, so the GC can collect what you dropped.

Rule of thumb: don't keep a small reslice of a large array around. Copy out what you want, and let the rest go.

### About nil-ing out references

Nil-ing out the references you drop (Scenario 3) is a legitimate escape hatch, but it's more destructive and error-prone than copying. Watch out for these downsides:

1. **It mutates the caller's data.** After `keepFirstTwoElementsOnlyMarkNil(foos)` returns, the original `foos` still has length 1,000, but elements 2–999 now have nil `v` fields. Any other code holding `foos` sees that mutation. Copying (Scenario 2) leaves the original untouched.

2. **It's easy to get wrong.** You must nil *every* pointer field you want released. If `Foo` later gains another `[]byte` or pointer field and you forget to nil it, the leak comes back silently. Copying only what you need is more robust to future changes.

3. **It doesn't shrink the slice itself.** The `[]Foo` backing array (all 1,000 struct headers) stays allocated — only the referenced heap objects are freed. With copying, you can drop the entire original backing array.

4. **It requires exclusive ownership.** You can only safely nil out references if you know nothing else is using those elements. If another goroutine or package holds `foos`, nil-ing is a footgun.

Also: explicitly nil-ing local variables at the end of a function (e.g. `two = nil; foos = nil`) is **ineffectual** — Go's compiler already treats those locals as dead once they're last read, and the GC collects based on reachability, not on manual nil-ing. `staticcheck` (SA4006/SA4016) flags such assignments as dead code. That's why the example drops them.

**Default to copying.** Reserve nil-ing for cases where you own the slice exclusively, memory is tight, you need to preserve indices/structure, and copying would be prohibitively expensive.

## Running the examples

Each subdirectory is a standalone `main.go`:

```bash
cd capacity-leak   && go run main.go
cd slice-pointers  && go run main.go
```

## Related

- `03-data-types/24-slice-copy/` — `copy` vs `append` semantics.
- `03-data-types/25-slice-append/` — append growth and capacity.
- `03-data-types/28-map-memory-leak/` — another retained-reference memory leak.
- `05-strings/41-substring-memory-leak/` — the string counterpart: slicing a log line keeps the whole string alive; `strings.Clone` or `[]byte` conversion copies it out.

In each case the small retained view pins the entire backing array, and the fix is the same — copy out the data you actually need instead of keeping a view into the larger allocation.
