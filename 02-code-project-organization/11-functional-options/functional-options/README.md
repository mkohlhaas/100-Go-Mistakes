# functional-options — why the `options` struct uses pointers

This directory contains the idiomatic Go fix for Mistake #11: **functional options** instead of a Java-style mutable builder.

The `options` struct holds its fields as pointers:

```go
type options struct {
	port *int
	host *string
}
```

## Why pointers?

**Pointers let you distinguish "not set" from "set to the zero value."**

With plain value types (`int`, `string`) there is no way to tell whether the user explicitly chose the zero value (port `0`, host `""`) or simply never called the option at all — both look identical.

With pointers, `nil` means "leave the default alone," while a non-nil pointer means "use this value."

## The problem with values

```go
type options struct {
	port int
	host string
}

func WithPort(p int) Option {
	return func(o *options) {
		o.port = p
	}
}
```

If the caller writes `WithPort(0)`, you cannot tell whether they meant "use port 0" or "I forgot to call `WithPort`, so keep the default." Both result in `port == 0`.

## The fix with pointers

```go
type options struct {
	port *int
	host *string
}

func WithPort(p int) Option {
	return func(o *options) {
		o.port = &p   // pointer to the argument
	}
}

func WithHost(h string) Option {
	return func(o *options) {
		o.host = &h
	}
}
```

Now each option sets only the fields it cares about, and `NewServer` applies defaults for anything still `nil`:

```go
port := defaultHTTPPort
if options.port != nil {
	if *options.port == 0 {
		port = randomPort()
	} else {
		port = *options.port
	}
}

host := defaultHost
if options.host != nil {
	host = *options.host
}
```

### What this enables

- `NewServer(WithPort(9000))` — port set, host defaults to `localhost`
- `NewServer(WithHost("api.example.com"))` — host set, port defaults to `8080`
- `NewServer()` — all defaults
- `NewServer(WithPort(0))` — explicitly zero (handled as a special case inside `WithPort` / `NewServer`)

### Helper functions

Because `&p` takes a pointer to a local variable, many codebases add tiny helpers so call sites stay readable:

```go
func intPtr(i int) *int  { return &i }
func strPtr(s string) *string { return &s }
```

## Trade-off

The cost is one extra pointer indirection and a nil-check before dereferencing. For an options struct built once at startup that's negligible, and the clarity of "unset vs. zero value" is worth it.

## Why `func(options *options) error` and not other shapes?

The `Option` type must let every option mutate the **same** config so changes accumulate across the variadic loop:

```go
func NewServer(opts ...Option) (*http.Server, error) {
	var options options   // one config, created once
	for _, opt := range opts {
		if err := opt(&options); err != nil {
			return nil, err   // every option gets the same pointer
		}
	}
	// options now reflects every field set by every option
	...
}
```

| Signature | What it does | Problem |
|-----------|--------------|---------|
| `func(*options) error` | Mutates the **one shared config** through a pointer | ✅ Correct — changes accumulate |
| `func(options) error` | Mutates a **local copy** | Changes are lost when the function returns |
| `func(*options)` | Same pointer, no error return | Works, but you can't validate per-option and fail fast |

The pointer (`*options`) is essential: without it, each option would mutate its own copy and `NewServer` would end up with an empty config. The `error` return is optional — some libraries drop it — but it lets an option reject bad input during construction rather than building an invalid server.

## Run it

```sh
go run main.go
```
