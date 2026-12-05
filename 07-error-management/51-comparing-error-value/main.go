package main

import (
	"database/sql"
	"errors"
	"fmt"
)

func listing1(err error) {
	if err != nil {
		if err == sql.ErrNoRows { // ⚠️ compares error value with ==
			fmt.Println("listing1: detected no rows via ==")
		} else {
			fmt.Println("listing1: missed no rows (err wrapped, == fails)")
		}
	}
}

func listing2(err error) {
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) { // 👍 compares error value with errors.Is
			fmt.Println("listing2: detected no rows via errors.Is")
		} else {
			fmt.Println("listing2: missed no rows")
		}
	}
}

func query() error {
	// Simulate a driver wrapping sql.ErrNoRows with %w.
	return fmt.Errorf("query failed: %w", sql.ErrNoRows) // wrapping the error with %w
}

func main() {
	listing1(query()) // Output: "listing1: missed no rows (err wrapped, == fails)"
	listing2(query()) // Output: "listing2: detected no rows via errors.Is"
}
