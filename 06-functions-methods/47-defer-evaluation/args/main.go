package main

import "fmt"

func main() {
	_ = f1()
	// notify:

	_ = f2()
	// notify: error

	_ = f3()
	// notify: error
}

// f1 demonstrates the mistake: defer captures status BY VALUE ("") at the
// time the defer statement runs, so reassigning status below has no effect on
// what notify prints.
func f1() error {
	var status string
	defer notify(status)

	status = "error" // ⚠️ ineffectual assignment to status
	return nil
}

// fix with pointer: the deferred call reads *status at execution time.
func f2() error {
	var status string
	defer notifyPtr(&status)

	status = "error"
	return nil
}

// fix with closure: the closure captures status by reference.
func f3() error {
	var status string
	defer func() {
		notify(status)
	}()

	status = "error"
	return nil
}

// value receiver
func notify(status string) {
	fmt.Println("notify:", status)
}

// pointer receiver
func notifyPtr(status *string) {
	fmt.Println("notify:", *status)
}
