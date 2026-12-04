# Range loop pointers — concepts

Example from *100 Go Mistakes and How to Avoid Them*, mistake #32:
a `range` loop **copies each element into the loop variable**, so taking the
address of the loop variable (`&v`) does not give you a pointer to the
collection element — it gives you a pointer to the loop variable itself.
Mutating through that pointer mutates a copy of the element, not the element
itself — on every iteration.

## The code

`main.go` walks through four ideas:

* **`Store.Put`** — pointers stored as map values. A value receiver can still
  mutate the shared map, because a map is a reference type: copying the struct
  copies only the map header, not the underlying hash table.
* **`updateMapValue`** — reading a `LargeStruct` out of a map yields a copy.
  Mutating the copy is discarded unless you write it back (`mapValue[id] =
  value`). The copy is expensive because `LargeStruct` is padded to ~8 KiB.
* **`updateMapPointer`** — storing `*LargeStruct` lets you mutate in place with
  no copy and no write-back.
* **The range loop** — `&v` addresses a copy of the element, not the element
  itself.

## The mistake

Taking the address of a range loop variable and expecting it to point at each
element in turn:

```go
// ⚠️ BUG: &v is a pointer to a copy, not to slice[i]
for _, v := range sliceOfLarge {
	pointers = append(pointers, &v) // entries may alias the same copy
	v.foo = "bar"                   // mutates the copy, not the element
}
```

## The fix

When you need to modify elements inside a `range` loop, avoid copying the
element:

* For **maps**, store pointers (`map[string]*LargeStruct`) and mutate through
  the pointer, as in `updateMapPointer`.
* For **slices**, mutate through the index rather than the copied value:

```go
for i := range sliceOfLarge {
	sliceOfLarge[i].foo = "bar" // mutates the original element
}
```

Or range over a slice of pointers so the loop variable is already a pointer to
the element.

## Run it

```bash
go run main.go
```

Example output:

```
Store has 2 entries (pointers stored by value receiver)

After updateMapValue: "bar"

After updateMapPointer: "bar" (mutated in place)

--- Proof that ptrs point to copies, not slice elements ---
&items[0] = 0x...  ptrs[0] = 0x...  same? false
&items[1] = 0x...  ptrs[1] = 0x...  same? false
&items[2] = 0x...  ptrs[2] = 0x...  same? false

After mutating through ptrs[i]: items = [{a 1} {b 2} {c 3}]

After mutating by index: items = [{a 10} {b 20} {c 30}]
```

## Reference

- [Go spec — For statements with range](https://go.dev/ref/spec#For_statements)
- [Go Blog — Go 1.22 loop variable semantics](https://go.dev/blog/loopvar-semantics)
- This is example **32** ("range loop pointers") from *100 Go Mistakes and How to Avoid Them*.
