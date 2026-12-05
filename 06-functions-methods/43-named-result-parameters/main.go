package main

import (
	"fmt"
	"io"
	"strings"
)

// =====================================================================
// 1. Named result basics: naked return
// =====================================================================

// f returns its argument via a named result parameter.
// The bare `return` statement returns the named result b.
func f(a int) (b int) {
	b = a
	return
}

// =====================================================================
// 2. Interface satisfaction: result names are not part of a type
// =====================================================================

// locator resolves addresses to coordinates.
// Note: the interface leaves its results unnamed; only the
// implementation names them — both have the same type, so they match.
type locator interface {
	getCoordinates(address string) (lat, lng float32, err error)
}

type loc struct{}

func (l loc) getCoordinates(address string) (lat, lng float32, err error) {
	return 0, 0, nil
}

// =====================================================================
// 3. Accumulating into named results across a loop
// =====================================================================

// ReadFull reads from r into buf until buf is full or an error occurs.
// Named results n and err are accumulated and returned by the bare return.
func ReadFull(r io.Reader, buf []byte) (n int, err error) {
	for len(buf) > 0 && err == nil {
		var nr int
		nr, err = r.Read(buf)
		n += nr
		buf = buf[nr:]
	}
	return
}

// =====================================================================
// 4. Naming results to document intent
// =====================================================================

// addNames documents its intent by naming the result sum.
func addNames(a, b int) (sum int) {
	sum = a + b
	return
}

// =====================================================================
// 5. Shadowing pitfall: a new scope hides the named result
// =====================================================================

// doublePitfall demonstrates the named-result shadowing pitfall with an if block.
// The if block introduces a NEW SCOPE: `result := x * 2` declares a NEW local
// variable named result in that scope, shadowing the named result parameter.
// The bare return is outside that block, so it returns the named result
// (still 0), not the local variable. doublePitfall(5) returns 0 instead of 10.
func doublePitfall(x int) (result int) {
	if x > 0 {
		result := x * 2 // ⚠️ new local shadows named result in the if scope
		_ = result
	}
	return // named result result is still 0
}

// doubleFixed correctly assigns to the named result without redeclaring it.
func doubleFixed(x int) (result int) {
	if x > 0 {
		result = x * 2 // assigns to named result, no new variable
	}
	return // named result result is now 10
}

// ---- //
// Main //
// ---- //

func main() {
	{
		// 1. Named result basics: naked return
		fmt.Println("f(42) =\t", f(42)) // f(42) =	 42
	}
	{
		// 2. Interface satisfaction: result names are not part of a type
		var l locator = loc{}
		lat, lng, err := l.getCoordinates("1600 Amphitheatre Parkway")
		fmt.Printf("getCoordinates: lat=%v lng=%v err=%v\n", lat, lng, err) // getCoordinates: lat=0 lng=0 err=<nil>
	}

	{
		// 3. Accumulating into named results across a loop
		reader := strings.NewReader("hello world")
		buf := make([]byte, 5)
		n, err := ReadFull(reader, buf)
		fmt.Printf("ReadFull: n=%d err=%v buf=%q\n", n, err, buf[:n]) // ReadFull: n=5 err=<nil> buf="hello"
	}

	{
		// 4. Naming results to document intent
		fmt.Printf("addNames(3, 4) =\t%d\n", addNames(3, 4)) // addNames(3, 4) =	7
	}

	{
		// 5. Shadowing pitfall: a new scope hides the named result
		res := doublePitfall(5)
		fmt.Printf("doublePitfall(5) =\t%d (want 10)\n", res) // doublePitfall(5) =	0 (want 10) doublePitfall(5) =	0 (want 10)

		res = doubleFixed(5)
		fmt.Printf("doubleFixed(5) =\t%d\n", res) // doubleFixed(5) =	10 doubleFixed(5) =	10
	}
}
