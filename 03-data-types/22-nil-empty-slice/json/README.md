# nil vs empty slice — `encoding/json` gotcha

This example (mistake #22 from *100 Go Mistakes*) demonstrates that **a nil slice and an empty slice are not the same value**, and `encoding/json` serializes them differently.

## Output

```
nil slice: []   isNil: true
empty slice: [] isNil: false

=== encoding/json v1 ===

nil slice:   {"ID":"foo","Operations":null}
empty slice: {"ID":"bar","Operations":[]}

=== encoding/json v2 ===

nil slice:   {"ID":"foo","Operations":[]}
empty slice: {"ID":"bar","Operations":[]}

→ with FormatNilSliceAsNull(true)
nil slice:   {"ID":"foo","Operations":null}
empty slice: {"ID":"bar","Operations":[]}
```

## Why they differ

Both slices have `len() == 0`, but `nilSlice == nil` while `emptySlice != nil`. Under the default `encoding/json`, Go treats these as distinct: nil becomes JSON `null`, while an empty slice becomes JSON `[]`.

| Declaration | Value | `encoding/json` output |
|---|---|---|
| `var nilSlice []float32` | **nil slice** — slice header pointer is `nil` | `null` |
| `make([]float32, 0)` | **empty slice** — backing array allocated, length/capacity are 0 | `[]` |

## Go 1.27 note — `encoding/json/v2`

Go 1.27 backs `encoding/json` with the v2 engine but **preserves v1 behavior by default**, so the import you choose matters:

| Import | Nil slice | Empty slice |
|---|---|---|
| `encoding/json` (default) | `null` | `[]` |
| `encoding/json/v2` | `[]` | `[]` |
| `encoding/json/v2` + `FormatNilSliceAsNull(true)` | `null` | `[]` |

Under `encoding/json/v2`, the nil-vs-empty distinction collapses — both serialize to `[]`. To keep `null` for nil slices under v2, pass `jsonV2.FormatNilSliceAsNull(true)` (the v1 package gained the same options, so you can adopt individual v2 behaviors without switching imports).

Per the Go 1.27 release notes, marshaling/unmarshaling behavior is preserved under the default import; only the exact text of error messages may differ. You opt into stricter v2 defaults only by importing `encoding/json/v2` explicitly.

## Why it matters

If an API client expects `"Operations":[]` but receives `"Operations":null` (or vice versa), it can break deserialization or client logic. The two are not interchangeable at the serialization boundary even though they are "empty" in Go terms.

## The fix

There are two conventions, each a trade-off:

**Option A — Normalize under the default package.** Keep `encoding/json` and turn nil slices into empty slices before marshalling (or pick one convention and document it):

```go
if customer.Operations == nil {
    customer.Operations = []float32{}
}
```

Both nil and empty then serialize as `[]`. You give up the ability to distinguish "not set" (`null`) from "explicitly empty" (`[]`) in JSON.

**Option B — Switch to `encoding/json/v2` (Go 1.27+).** Under v2, both nil and empty slices already serialize as `[]`, so there's nothing to normalize:

```go
import json2 "encoding/json/v2"

b, _ := json2.Marshal(customer)
```

This also collapses the distinction — `null` for nil slices is gone entirely unless you opt back in with `json2.FormatNilSliceAsNull(true)`.

The real fix isn't either specific approach; it's **being explicit about which convention you use and documenting it**, because an API client expecting `"Operations":[]` but receiving `"Operations":null` (or vice versa) can break deserialization or client logic.

### Key lesson

Nil and empty slices look the same (`len() == 0`) but are different values. Be explicit about which one you mean, especially when crossing serialization boundaries like JSON — and check which `encoding/json` import your code uses under Go 1.27.
