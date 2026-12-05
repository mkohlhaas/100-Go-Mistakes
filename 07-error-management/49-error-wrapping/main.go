package main

import (
	"errors"
	"fmt"
)

// ------------ //
// 1. Bar Error //
// ------------ //

type barError struct{}

func (b barError) Error() string {
	return "bar error"
}

func bar() error {
	return barError{}
}

// ------------ //
// 2. Bar Error //
// ------------ //

type WrappedError struct {
	Err error
}

func (w WrappedError) Error() string {
	return "bar failed:" + w.Err.Error()
}

// -------- //
// Listings //
// -------- //

// unwrapped error
func listing1() error {
	err := bar()
	if err != nil {
		return err
	}
	// ...
	return nil
}

// Output:
// listing1 (unwrapped) -> bar error
//   errors.Unwrap: <nil>
//   errors.Is(barError{}): true

// wrapping error directly
func listing2() error {
	err := bar()
	if err != nil {
		return WrappedError{Err: err}
	}
	// ...
	return nil
}

// Output:
// listing2 (custom wrapper, no Unwrap) -> bar failed:bar error
//   errors.Unwrap: <nil>
//   errors.Is(barError{}): false

// wrapping error with fmt.Errorf and %w
func listing3() error {
	err := bar()
	if err != nil {
		return fmt.Errorf("bar failed: %w", err)
	}
	// ...
	return nil
}

// Output:
// listing3 (%w wraps error) -> bar failed: bar error
//   errors.Unwrap: bar error
//   errors.Is(barError{}): true

// ⚠️ BUG: %v instead of %w
func listing4() error {
	err := bar()
	if err != nil {
		return fmt.Errorf("bar failed: %v", err)
	}
	// ...
	return nil
}

// Output:
// listing4 (%v loses error) -> bar failed: bar error
//   errors.Unwrap: <nil>
//   errors.Is(barError{}): false

// listing5 builds a longer error chain: listing5 -> listing3 -> bar
func listing5() error {
	err := listing3()
	if err != nil {
		return fmt.Errorf("outer operation failed: %w", err)
	}
	return nil
}

// Output:
// listing5 (longer chain) -> outer operation failed: bar failed: bar error
//   errors.Unwrap: bar failed: bar error
//   errors.Is(barError{}): true

// ---- //
// Main //
// ---- //

func main() {
	listings := []struct {
		name string
		fn   func() error
	}{
		{"listing1 (unwrapped)", listing1},
		{"listing2 (custom wrapper, no Unwrap)", listing2},
		{"listing3 (%w wraps error)", listing3},
		{"listing4 (%v loses error)", listing4},
		{"listing5 (longer chain)", listing5},
	}

	for _, l := range listings {
		err := l.fn()
		fmt.Printf("%s -> %v\n", l.name, err)
		if err == nil {
			continue
		}

		unwrapped := errors.Unwrap(err)
		fmt.Printf("  errors.Unwrap: %v\n", unwrapped)
		fmt.Printf("  errors.Is(barError{}): %v\n", errors.Is(err, barError{}))
	}

	// Walk a longer chain: listing5 -> listing3 -> bar.
	err5 := listing5()
	fmt.Println()
	fmt.Println("listing5 chain walk:")
	for err := err5; err != nil; err = errors.Unwrap(err) {
		fmt.Printf("  %v\n", err)
	}
	fmt.Printf("  errors.Is(err5, barError{}): %v\n", errors.Is(err5, barError{}))

	// Output:
	// listing5 chain walk:
	//
	//	outer operation failed: bar failed: bar error
	//	bar failed: bar error
	//	bar error
	//	errors.Is(err5, barError{}): true
}
