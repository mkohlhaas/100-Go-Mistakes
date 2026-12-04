package main

import (
	"fmt"
	"maps"
)

func main() {
	listing1()
	listing2()
	listing3()
	listing4()
	listing5()
}

func listing1() {
	m := map[int]bool{
		0: true,
		1: false,
		2: true,
	}

	// ⚠️ BAD: adding entries to m while ranging over it. New keys (10+k) may or
	// may not be visited by the range loop, so the result is non-deterministic.
	for k, v := range m {
		if v {
			m[10+k] = true
		}
	}

	// ⚠️ 20 has been added in this run
	fmt.Println(m) // map[0:true 1:false 2:true 10:true 12:true 20:true]
}

func listing2() {
	m := map[int]bool{
		0: true,
		1: false,
		2: true,
	}

	m2 := copyMap(m)

	for k, v := range m {
		if v {
			m2[10+k] = true
		}
	}

	fmt.Println(m2) // map[0:true 1:false 2:true 10:true 12:true]
}

func listing3() {
	m := map[int]bool{
		0: true,
		1: false,
		2: true,
	}

	m2 := make(map[int]bool)

	for k, v := range m {
		m2[k] = v
		if v {
			m2[10+k] = true
		}
	}

	fmt.Println(m2) // map[0:true 1:false 2:true 10:true 12:true]
}

func listing4() {
	m := map[int]bool{
		0: true,
		1: false,
		2: true,
	}

	// Idiomatic: collect the changes first, then apply them to m after the loop.
	// You may not add or delete keys while ranging over the map (the result is
	// non-deterministic). Updating an existing key's value is fine, but adding
	// new keys like m[10+k] during iteration is not.
	// The Go specification does not guarantee whether that newly added key will
	// be visited later in the same loop or skipped!
	var toAdd []int
	for k, v := range m {
		if v {
			toAdd = append(toAdd, 10+k)
		}
	}

	for _, k := range toAdd {
		m[k] = true
	}

	fmt.Println(m) // map[0:true 1:false 2:true 10:true 12:true] (order varies)
}

func listing5() {
	m := map[int]bool{
		0: true,
		1: false,
		2: true,
	}

	// Simplest for a local variable: iterate over m, build m2, then rebind m = m2.
	m2 := copyMap(m)
	for k, v := range m {
		if v {
			m2[10+k] = true
		}
	}

	// The caveat: this only rebinds the local variable m. If m was a function
	// parameter or a struct field, the caller/struct still points to the old
	// map and won’t see your changes.
	m = m2 // m now points at the updated copy

	fmt.Println(m) // map[0:true 1:false 2:true 10:true 12:true] (order varies)
}

func copyMap(m map[int]bool) map[int]bool {
	res := make(map[int]bool, len(m))
	maps.Copy(res, m)
	return res
}
