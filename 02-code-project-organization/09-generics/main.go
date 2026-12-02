package main

import (
	"fmt"
	"slices"
	"sort"
)

func getKeys(m any) ([]any, error) {
	switch t := m.(type) {
	default:
		return nil, fmt.Errorf("unknown type: %T", t)
	case map[string]int:
		var keys []any
		for k := range t {
			keys = append(keys, k)
		}
		return keys, nil
	case map[int]string:
		// ...
	}

	return nil, nil
}

func getKeysGenerics[K comparable, V any](m map[K]V) []K {
	var keys []K
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

type customConstraint interface {
	~int | ~string
}

func getKeysWithConstraint[K customConstraint, V any](m map[K]V) []K {
	var keys []K
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

type Node[T any] struct {
	Val  T
	next *Node[T]
}

func (n *Node[T]) Add(next *Node[T]) {
	n.next = next
}

// ---------------------------------------------------------------------------
// OBSOLETE — sort.Interface (pre-Go 1.21). Kept here as a reference of the old
// style. It works, but requires a wrapper type plus Len/Less/Swap boilerplate.
// ---------------------------------------------------------------------------

type SliceFn[T any] struct {
	S       []T
	Compare func(T, T) bool
}

func (s SliceFn[T]) Len() int           { return len(s.S) }
func (s SliceFn[T]) Less(i, j int) bool { return s.Compare(s.S[i], s.S[j]) }
func (s SliceFn[T]) Swap(i, j int)      { s.S[i], s.S[j] = s.S[j], s.S[i] }

// ---------------------------------------------------------------------------
// MODERN — slices package (Go 1.21+). No wrapper type, no interface methods.
// slices.Sort works for comparable types; slices.SortFunc takes a comparator.
// ---------------------------------------------------------------------------

// sortModernInts is the modern equivalent of the SliceFn example above.
// int is comparable, so no comparator is needed.
func sortModernInts(s []int) {
	slices.Sort(s)
}

// sortModernFunc shows slices.SortFunc with an explicit comparator.
// Note: slices.SortFunc takes a cmp-style func(a, b T) int (-1/0/+1),
// unlike sort.Interface.Less which returns a bool.
func sortModernFunc[T any](s []T, cmp func(T, T) int) {
	slices.SortFunc(s, cmp)
}

func main() {
	fmt.Println("--- OLD: sort.Interface ---")
	old := SliceFn[int]{
		S: []int{3, 2, 1},
		Compare: func(a, b int) bool {
			return a < b
		},
	}
	sort.Sort(old)
	fmt.Println(old.S) // [1 2 3]

	fmt.Println("--- NEW: slices.Sort (comparable) ---")
	nums := []int{3, 2, 1}
	slices.Sort(nums)
	fmt.Println(nums) // [1 2 3]

	fmt.Println("--- NEW: slices.SortFunc (comparator) ---")
	more := []int{3, 2, 1}
	slices.SortFunc(more, func(a, b int) int {
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	fmt.Println(more) // [1 2 3]

	fmt.Println("--- NEW: slices.Sort on strings ---")
	strs := []string{"c", "a", "b"}
	slices.Sort(strs)
	fmt.Println(strs) // [a b c]

	fmt.Println("--- GENERICS: getKeys (any) ---")
	intMap := map[string]int{"a": 1, "b": 2}
	keys, err := getKeys(intMap)
	fmt.Println(keys, err) // could be [a b] or [b a], err is nil
	_, err = getKeys(42)
	fmt.Println(err) // unknown type: int

	fmt.Println("--- GENERICS: getKeysGenerics ---")
	strMap := map[string]int{"x": 9, "y": 8}
	fmt.Println(getKeysGenerics(strMap)) // could be [x y] or [y x]
	intMap2 := map[int]string{1: "one", 2: "two"}
	fmt.Println(getKeysGenerics(intMap2)) // could be [1 2] or [2 1]

	fmt.Println("--- MAP iteration order is randomized ---")
	ordMap := map[string]int{"a": 1, "b": 2, "c": 3, "d": 4, "e": 5}
	for range 3 {
		var order []string
		for k := range ordMap {
			order = append(order, k)
		}
		fmt.Println(order) // could be [b c d e a], [e a b c d], [d e a b c], ...
	}

	fmt.Println("--- GENERICS: getKeysWithConstraint ---")
	type MyInt int
	constraintMap := map[MyInt]string{1: "one", 2: "two"}
	fmt.Println(getKeysWithConstraint(constraintMap)) // could be [1 2] or [2 1]

	fmt.Println("--- GENERICS: Node[T] ---")
	n1 := &Node[int]{Val: 10}
	n2 := &Node[int]{Val: 20}
	n1.Add(n2)
	fmt.Println(n1.Val, n1.next.Val) // 10 20

	fmt.Println("--- MODERN: sortModernInts ---")
	ints := []int{3, 2, 1}
	sortModernInts(ints)
	fmt.Println(ints) // [1 2 3]

	fmt.Println("--- MODERN: sortModernFunc ---")
	nums = []int{3, 2, 1}
	sortModernFunc(nums, func(a, b int) int {
		if a < b {
			return -1
		}
		if a > b {
			return 1
		}
		return 0
	})
	fmt.Println(nums) // [1 2 3]
}
