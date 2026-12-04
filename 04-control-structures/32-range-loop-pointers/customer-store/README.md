# Customer Store — Range Loop Pointer Mistake

A small Go example demonstrating mistake **#32** from *100 Go Mistakes*:
**storing pointers to range-loop variables in a map**.

## The problem

```go
func (s *Store) storeCustomers(customers []Customer) {
	for _, customer := range customers {
		fmt.Printf("%p\n", &customer)
		s.m[customer.ID] = &customer
	}
}
```

`range` copies each element into the loop variable `customer`. Taking `&customer`
gives you a pointer to that **copy**, not a pointer into the slice's backing
array (`&customers[i]`). So every entry in `s.m` points at a distinct copy of
each customer rather than at the elements inside `customers`:

```
=== storeCustomers ===
0xbbf2621c030
0xbbf2621c048
0xbbf2621c060
key=3, value=&main.Customer{ID:"3", Balance:0}
key=1, value=&main.Customer{ID:"1", Balance:10}
key=2, value=&main.Customer{ID:"2", Balance:-10}
```
(Map iteration order is non-deterministic; the key order may vary.)

(The addresses differ per iteration on Go ≥1.22, so entries no longer all alias
the last customer — but they still point at copies, not the slice elements.)

That matters because mutating through `s.m[id]` mutates the copy, not the
original slice element, and any code that expects `s.m` to reflect changes made
to `customers[i]` will be disappointed.

## The fix

**Index into the slice directly** — this takes the address of each element in
the backing array, with no copy at all:

```go
func (s *Store) storeCustomers(customers []Customer) {
	for i := range customers {
		customer := &customers[i]
		s.m[customer.ID] = customer
	}
}
```

This is the preferred fix: it avoids the copy entirely and the stored pointers
refer to the actual slice elements.

If you must range by value, copy before taking the address:

```go
for _, customer := range customers {
	current := customer
	s.m[current.ID] = &current
}
```

On Go ≥1.22 this copy is unnecessary for correctness (each iteration already
has its own variable), but it still produces pointers to copies rather than to
the slice elements, so the index-based version above remains cleaner.

## Run it

```bash
go run main.go
```

`main` calls all three versions so you can compare their output side by side.

## Lesson

Never store `&loopVar` from a `for ... range` loop expecting it to point at the
collection element — it points at a copy. Index into the underlying slice or
array (`&customers[i]`) instead.
