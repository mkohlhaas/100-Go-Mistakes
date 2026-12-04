# Map iteration

Example from "100 Go Mistakes" — mistake 33: iterating over a map while modifying it.

## What it shows

Go maps are unordered, and their contents may change while you range over them. Adding entries to a map during iteration is allowed, but entries added during iteration may or may not be produced by the range loop — there is no guarantee.

- **listing1** modifies the map (`m[10+k] = true`) while ranging over it. Because the map grows during iteration, newly added keys may or may not be visited, so the output is non-deterministic.
- **listing2** avoids the problem by iterating over `m` and writing changes into a separate copy (`m2`, built with `maps.Copy`). The output is deterministic. The line `m2[k] = v` is redundant here because `maps.Copy` already copied every entry into `m2` first.
- **listing3** is the same idea, but `m2` starts empty, so `m2[k] = v` is required to carry each original entry into the copy before adding new keys.
- **listing4** mutates the *original* map `m` idiomatically: collect the changes during iteration, then apply them after the loop finishes so nothing is added or removed while ranging.
- **listing5** is the simplest approach for a local variable: build the updated copy `m2`, then rebind `m = m2` so `m` points at the new map.

## Run it

```sh
go run main.go
```

## Fix

Never add or delete entries in the map you are currently ranging over. If you need to update a map based on its own contents, iterate over the original and:

- **apply changes to a copy** — `maps.Copy` (Go 1.21+) makes the copy one line. If `m` is a local variable you can then simply rebind `m = m2` so `m` points at the updated copy.
- **or collect the changes first and apply them after the loop finishes** — this mutates the original map safely.
