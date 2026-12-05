package main

import "errors"

func notify() error {
	return errors.New("failed to notify")
}

func listing1() {
	// ...

	notify() // ⚠️ Error return value is not checked
}

func listing2() {
	// ...

	// Notifications are sent in best effort.
	// Hence, it's accepted to miss some of them in case of errors.
	_ = notify()
}

func main() {
	listing1()
	listing2()
}
