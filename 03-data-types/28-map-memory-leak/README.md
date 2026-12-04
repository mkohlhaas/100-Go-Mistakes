# 28-map-memory-leak — Deleting map entries doesn't free memory

Demonstrates that deleting all entries from a Go map does not free the map's backing memory, even after garbage collection.

## The core idea

`main.go` allocates a `map[int][128]byte`, inserts 1,000,000 elements (~294 MB), then deletes every element and runs `runtime.GC()`.

Despite all entries being removed, the process still holds ~287 MB. Go maps never shrink their internal bucket array — deleted entries are marked empty, but the memory stays allocated for the lifetime of the map.

`delete` removes an entry from the map, but it does not free the map's allocated memory. To actually reclaim it, replace the map with a fresh one so the old one becomes unreachable:

```go
m = make(map[int][128]byte)
```

## Output

```
0 MB
294 MB
287 MB
```

## Run it

```bash
go run main.go
```

Need Go 1.13+ for the `1_000_000` digit separator.

## Related

This is mistake #28 from [100-go-mistakes](https://github.com/100-go-mistakes/100-go-mistakes): "Assuming maps free memory when entries are deleted."
