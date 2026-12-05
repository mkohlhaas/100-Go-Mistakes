# 41 - Substring memory leak

Example for "substring memory leak" from *100 Go Mistakes and How to Avoid Them*.

## The mistake

In Go, slicing a string does **not** copy its data:

```go
uuid := log[:36]
```

The resulting substring shares the underlying byte array of the original
string. As long as `uuid` is kept alive (e.g. stored in a struct, cached, or
passed around), the **entire** original `log` string stays in memory too —
even if you only needed 36 bytes from a multi-megabyte log line. That is a
memory leak.

## The fixes

`main()` extracts a 36-character UUID from each log line three ways:

| Approach | Code | Verdict |
|----------|------|---------|
| `handleLog1` | `uuid := log[:36]` | ❌ Leaks — keeps the whole log string alive |
| `handleLog2` | `uuid := string([]byte(log[:36]))` | ✅ Copies — `[]byte`→`string` allocates a new backing array |
| `handleLog3` | `uuid := strings.Clone(log[:36])` | ✅ Copies — idiomatic, dedicated function (Go 1.17+) |

Prefer `strings.Clone` for clarity; it says exactly what you intend.

The valid logs are processed by all three handlers, so each UUID appears three
times in the stored list. The `"short"` line fails the length check in every
handler and prints an error instead.

## Byte slicing on runes

`main()` also shows that slicing by bytes cuts multi-byte characters:

```go
s1 = "Hêllo, World!"
s2 = string([]rune(s1)[:5]) // "Hêllo", safe
```

Use rune conversion when slicing text that may contain non-ASCII characters.

## Run it

```sh
go run .
```

Output:

```
Hello
Hêllo
handleLog1: log is not correctly formatted
handleLog2: log is not correctly formatted
handleLog3: log is not correctly formatted

Stored UUIDs:
  - 00000000-0000-0000-0000-000000000001
  - 00000000-0000-0000-0000-000000000001
  - 00000000-0000-0000-0000-000000000001
  - 00000000-0000-0000-0000-000000000002
  - 00000000-0000-0000-0000-000000000002
  - 00000000-0000-0000-0000-000000000002
  - 00000000-0000-0000-0000-000000000003
  - 00000000-0000-0000-0000-000000000003
  - 00000000-0000-0000-0000-000000000003
```

## Note on scale

In this example the log lines are only ~60–70 bytes and the UUID is 36 bytes, so keeping the whole line instead of just the UUID wastes maybe 30–40 bytes per entry. Across a handful of entries, that's negligible.

The example uses short strings because they're small, readable, and run instantly — the goal is to show the pattern, not to measure a leak in this specific run.

Where it actually matters is real-world data:

- A stack trace or request log line that's kilobytes or megabytes
- Keeping a 36-byte request ID from a 2 MB JSON payload
- Parsing a large CSV row and holding onto one small field

In those cases `uuid := log[:36]` pins the entire multi-megabyte buffer in memory for as long as the UUID is retained, even though your code only ever touches 36 bytes. The fix (`strings.Clone`, `[]byte` conversion, etc.) matters there because the retained memory is huge relative to what you actually need.

Requires Go 1.17 or later (`strings.Clone`).

## Related

This is the string counterpart to the slice memory-leak examples in `03-data-types/26-slice-memory-leak/`. The same root cause — a slice/substring header pointing into a shared backing array — applies to both strings and slices:

- `03-data-types/26-slice-memory-leak/capacity-leak/` — reslicing a 1 MB `[]byte` down to 5 bytes pins the whole buffer.
- `03-data-types/26-slice-memory-leak/slice-pointers/` — reslicing a slice of large pointers keeps every referenced object alive.

The fix is identical: copy the data you need out instead of retaining a view into the larger allocation. In each case the small retained view pins the entire backing array, and the fix is the same — copy out the data you actually need instead of keeping a view into the larger allocation.
