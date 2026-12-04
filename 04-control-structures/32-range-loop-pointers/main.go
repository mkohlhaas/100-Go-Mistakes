package main

import "fmt"

// ----- //
// Store //
// ----- //

type Foo struct{}

type Store struct {
	m map[string]*Foo // map values are *Foo pointers (8 bytes each)
}

// Put takes Store by VALUE, so `s` is a copy of the struct.
// BUT: maps are reference types — copying the struct copies only the map
// header (a pointer to the shared hash table), not the underlying entries.
// So `s.m[id] = foo` writes to the SAME hash table the original store sees.
//
// What gets copied here:
//   - the Store struct header (small)
//   - the pointer `foo` (8 bytes)
//
// What does NOT get copied:
//   - the *Foo it points to (shared)
//   - the map's underlying hash table (shared)
func (s Store) Put(id string, foo *Foo) {
	s.m[id] = foo // copies the pointer `foo` (8 bytes) into the shared map
}

// ----------- //
// LargeStruct //
// ----------- //

type LargeStruct struct {
	foo string
	_   [1024]int64 // padding: ~8 KiB, makes this struct expensive to copy
}

// updateMapValue demonstrates the expensive-copy trap.
//
// `mapValue[id]` copies the ENTIRE LargeStruct (~8 KiB) out of the map into
// `value`. Mutating `value.foo` mutates only that copy, so the change is
// lost unless written back with `mapValue[id] = value`.
//
// Copies made:
//  1. value := mapValue[id]   — copies ~8 KiB out of the map
//  2. mapValue[id] = value    — copies ~8 KiB back into the map
func updateMapValue(mapValue map[string]LargeStruct, id string) {
	value := mapValue[id] // COPY #1: whole LargeStruct (~8 KiB) copied out
	value.foo = "bar"     // mutates the copy only
	mapValue[id] = value  // COPY #2: whole LargeStruct (~8 KiB) copied back
}

// updateMapPointer stores *LargeStruct, so there is no large-struct copy.
//
// `mapPointer[id]` copies only the pointer (8 bytes). Mutating through that
// pointer writes directly to the original struct — no copy, no write-back.
//
// Copies made:
//   - mapPointer[id]: copies only the pointer (8 bytes), NOT the LargeStruct
func updateMapPointer(mapPointer map[string]*LargeStruct, id string) {
	mapPointer[id].foo = "bar" // mutates the original element in place
}

// ---- //
// Main //
// ---- //

func main() {
	// --- Pointers as map values (Store) ---
	store := Store{m: make(map[string]*Foo)}
	store.Put("a", &Foo{})
	store.Put("b", &Foo{})
	fmt.Printf("Store has %d entries (pointers stored by value receiver)\n", len(store.m))

	fmt.Println()

	// --- Map values are copies (updateMapValue) ---
	valueMap := map[string]LargeStruct{
		"x": {foo: "baz"},
	}
	updateMapValue(valueMap, "x")
	fmt.Printf("After updateMapValue: %q\n", valueMap["x"].foo) // "bar" — written back

	fmt.Println()

	// --- Pointers avoid copying the large struct (updateMapPointer) ---
	pointerMap := map[string]*LargeStruct{
		"y": {foo: "baz"}, // same syntax as for value above
	}
	updateMapPointer(pointerMap, "y")
	fmt.Printf("After updateMapPointer: %q (mutated in place)\n", pointerMap["y"].foo)

	fmt.Println()

	// --- Range loop pointer mistake ---
	// `range` copies each element into `item`. `item` is a copy of
	// items[i], so `&item` is the address of that copy — not &items[i].
	type Item struct {
		name string
		val  int
	}
	items := []Item{{name: "a", val: 1}, {name: "b", val: 2}, {name: "c", val: 3}}

	var ptrs []*Item
	for _, item := range items {
		// Copy happens here: `item` is a copy of items[i].
		// &item addresses that copy (fresh per iteration on Go ≥1.22).
		ptrs = append(ptrs, &item) // &item points to a copy of the element
	}

	fmt.Println("--- Proof that ptrs point to copies, not slice elements ---")

	// 1. Address comparison: &items[i] != ptrs[i]
	for i := range items {
		fmt.Printf("&items[%d] = %p  ptrs[%d] = %p  same? %v\n",
			i, &items[i], i, ptrs[i], &items[i] == ptrs[i])
	}
	fmt.Println()

	// --- Mistake: mutating through ptrs[i] mutates a copy, not the element ---
	for _, p := range ptrs {
		p.val *= 10 // mutates the copy that ptrs[i] points at — items[i] is unchanged
	}
	fmt.Println("After mutating through ptrs[i]: items =", items) // [{a 1} {b 2} {c 3}] — unchanged

	// --- Fix: mutate through the index ---
	// `items[i]` refers directly to the element in the backing array — no copy.
	for i := range items {
		items[i].val *= 10 // mutates the original element
	}
	fmt.Println("After mutating by index: items =", items) // [{a 10} {b 20} {c 30}]
}
