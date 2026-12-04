# Range loop pointers — Mistake #32

Examples from *100 Go Mistakes and How to Avoid Them*, mistake **32**:
a `range` loop **copies each element into the loop variable**, so taking the
address of the loop variable (`&v`) does not point at the collection element
— it points at a copy of it. Storing `&v` therefore gives you pointers to
copies, not to the actual elements, which leads to bugs when those pointers are
saved into maps, slices, or other long-lived structures.

This directory contains two focused examples:

- [`concepts/`](./concepts) — pointers as map values, copying large structs
  out of maps, pointers avoiding the copy, and the range-loop-pointer mistake
  including Go 1.22 per-iteration variable semantics.
- [`customer-store/`](./customer-store) — storing `&customer` from a `range`
  loop into a map, why every entry points at a copy instead of the element, and
  two fixes (copy before `&`, or index into the slice directly).

## The core rule

```go
for _, v := range slice {
    pointers = append(pointers, &v) // &v is &a copy, not &slice[i]
}
```

`range` assigns each element to a fresh copy in `v`. Taking `&v` gives you the
address of that copy, not the address of the element inside the backing array
or map.
Mutating through `&v` mutates the copy, not the element; stashing `&v` in a
map or slice can alias the wrong variable entirely.

## The fix

When you need to modify or remember elements while ranging, avoid copying:

* **Slices:** mutate through the index, or take the address of the element
  directly:

  ```go
  for i := range items {
      items[i].val *= 10
  }
  ```

  ```go
  for i := range customers {
      s.m[customers[i].ID] = &customers[i] // points into the backing array
  }
  ```

* **Maps:** store pointers (`map[string]*T`) and mutate through the pointer,
  so there is no copy to write back:

  ```go
  m[id].foo = "bar" // mutates the original element directly
  ```

## How to run

Each subdirectory is a standalone `main` package:

```sh
cd concepts      # or customer-store
go run main.go
```

## Related files

- `concepts/main.go` — map pointers, large-struct copies, range-loop variables
- `concepts/README.md` — detailed walk-through of the concept example
- `customer-store/main.go` — buggy and fixed customer storage in a map
- `customer-store/README.md` — detailed walk-through of the customer-store example

## Reference

- [Go spec — For statements with range](https://go.dev/ref/spec#For_statements)
- [Go Blog — Go 1.22 loop variable semantics](https://go.dev/blog/loopvar-semantics)
- Example **32** ("range loop pointers") from *100 Go Mistakes and How to Avoid Them*.
