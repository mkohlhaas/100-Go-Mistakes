package main

import (
	"fmt"
	"reflect"
)

func check(label string, v any) {
	t := reflect.TypeOf(v)
	fmt.Printf("%-35s Comparable=%-5v Kind=%s\n", label, t.Comparable(), t.Kind())
}

func main() {
	fmt.Println("=== Comparable types ===")
	check("int", 1)
	check("string", "hi")
	check("bool", true)
	check("ptr", &struct{}{})
	check("chan", make(chan int))
	check("array [3]int", [3]int{1, 2, 3})
	check("struct (comparable)", struct{ A int }{1})
	check("interface holding int", any(3))

	fmt.Println("\n=== Non-comparable types ===")
	check("slice", []int{1, 2})
	check("map", map[string]int{"a": 1})
	check("func", func() {})
	check("struct w/ slice field", struct{ Ops []int }{})
	check("struct w/ map field", struct{ M map[string]int }{})
	check("struct w/ func field", struct{ F func() }{})

	// isComparable inspects the *dynamic* type stored inside an interface.
	// reflect.Type.Comparable() alone on an interface type can be misleading:
	// comparing two interface{} values holding non-comparable concrete types panics.
	fmt.Println("\n=== isComparable (dynamic type check) ===")
	fmt.Println("any(3):", isComparable(any(3)))
	fmt.Println("any([]int{1}):", isComparable(any([]int{1})))
	fmt.Println("nil interface:", isComparable((any)(nil)))
}

func isComparable(v any) bool {
	t := reflect.TypeOf(v)
	if t == nil {
		// nil interface — comparable
		return true
	}
	if t.Kind() == reflect.Interface {
		// inspect the concrete value stored inside
		if rv := reflect.ValueOf(v); rv.IsValid() && !rv.IsNil() {
			t = rv.Type()
		}
	}
	return t.Comparable()
}
