# Copying `sync` types (Mistake #74)

Example from *100 Go Mistakes and How to Avoid Them*, chapter on concurrency — mistake **74: Copying a `sync.Mutex` (or any `sync` type) by value**.

## The Code

`main.go` defines two counters that guard a `map[string]int` with a `sync.Mutex`:

| Type | Mutex field | Receiver | Safe? |
|---|---|---|---|
| `WordCounter1` | `mu sync.Mutex` (by value) | value receiver `(c WordCounter1)` | ❌ No |
| `WordCounter2` | `mu *sync.Mutex` (pointer) | pointer receiver `(c *WordCounter2)` | ✅ Yes |

`main` launches two goroutines that each call `Increment` on a `WordCounter1/WordCounter2` value:

```go
wordCounter1 := NewWordCounter1()

go func() {
    wordCounter1.Increment("foo")
}()
go func() {
    wordCounter1.Increment("bar")
}()

time.Sleep(10 * time.Millisecond)
```

## The Mistake

`sync.Mutex` (and `sync.RWMutex`, `sync.WaitGroup`, `sync.Once`, `sync.Pool`, `sync.Map`, `sync.Cond`, `atomic.*` types, channels, etc.) **must not be copied**. A mutex contains internal state (an internal semaphore/waiter queue); copying the struct copies that state, so every copy has its own, independent lock.

Here the damage is compounded by the **value receiver**:

```go
func (c WordCounter1) Increment(name string) {
    c.mu.Lock()          // locks the copy's mutex, not the original's
    defer c.mu.Unlock()
    c.counters[name]++   // map is a reference type: both copies write to the same map
}
```

When `wordCounter1.Increment("foo")` is called, `c` is a copy of `WordCounter1`. `c.mu` is a copy of the mutex, so `Lock`/`Unlock` operate on a mutex that no other goroutine ever touches. The map itself is a reference type, so both copies write to the same underlying map — but without mutual exclusion. The two goroutines therefore increment `counters["foo"]` / `counters["bar"]` concurrently — a **data race** on the shared map.

Run with the race detector to see it:

```bash
go run -race main.go
```

Typical output:

```
WARNING: DATA RACE
Write at 0x... by goroutine 6:
  main.(*WordCounter1).Increment(...)
    ...
Previous write at 0x... by goroutine 7:
  ...
```

## The Fix

Never copy a value that contains a `sync` type. Either:

1. **Store a pointer to the mutex** (`mu *sync.Mutex`) — copying the struct copies the pointer, which still refers to the same mutex, so all copies synchronize on the same lock. This is what `WordCounter2` does.

   ```go
   type WordCounter2 struct {
       mu       *sync.Mutex // good
       counters map[string]int
   }

   func NewWordCounter2() WordCounter2 {
       return WordCounter2{
           mu:       &sync.Mutex{},
           counters: map[string]int{},
       }
   }

   func (c *WordCounter2) Increment(name string) {
       c.mu.Lock()
       defer c.mu.Unlock()
       c.counters[name]++
   }
   ```

### Would a value receiver work for `WordCounter2`?

Yes, but you should not do it:

```go
// ⚠️ fragile — do not use
func (c WordCounter2) Increment(name string) {
    c.mu.Lock()          // c is a copy, but c.mu is a pointer → same mutex
    defer c.mu.Unlock()
    c.counters[name]++   // map is a reference type → same underlying map
}
```

Because `mu` is a `*sync.Mutex` (a pointer), copying the struct copies the **pointer**, so original and copy lock the same mutex. And because `counters` is a map (a reference type), the copy writes to the same underlying map. So mutual exclusion and persistence happen to hold.

But this is fragile and misleading:

- If `mu` is ever changed from `*sync.Mutex` to `sync.Mutex` (by value), copying the struct copies the **mutex itself** — each call locks a different mutex and mutual exclusion vanishes (the exact `WordCounter1` bug).
- If `counters` were any non-reference type, increments on the copy would not persist to the original.
- A value receiver falsely signals "I don't mutate the receiver," while this method mutates shared state through the map and mutex pointers.
- `go vet`'s `copylocks` check exists to catch copying lock-bearing structs; relying on pointer fields to "get away" with copying defeats its purpose.

Keep the pointer receiver:

```go
func (c *WordCounter2) Increment(name string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.counters[name]++
}
```

## Key Rules

1. **Never copy `sync` types** — `sync.Mutex`, `sync.RWMutex`, `sync.WaitGroup`, `sync.Once`, `sync.Pool`, `sync.Map`, `sync.Cond`, channels, `atomic` types, etc.
2. **Prefer `*sync.Mutex`** if the struct itself must be copied or passed by value.
3. **Otherwise pass the struct by pointer** and use pointer receivers so nothing is copied.
4. **Run `go vet`** (it includes `copylocks`) and `go run -race` to catch these mistakes.

## Running

```bash
go run main.go
go run -race main.go   # demonstrates the data race on the buggy WordCounter1
go vet ./...
```

## Related

- Parent folder: `09-concurrency-practice`
- Book: *100 Go Mistakes and How to Avoid Them* by Teiva Harsanyi (Mistake 74)
- Previous topic in this chapter: `73-errgroup`, `72-cond`, `70-mutex-slices-maps`
