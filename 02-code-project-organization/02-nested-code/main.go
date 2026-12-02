package main

import (
	"errors"
	"fmt"
)

// join1 demonstrates the "arrow anti-pattern" (also called arrow code).
// Every validity check is wrapped inside an `else` block, so the successful
// path keeps drifting to the right — the code looks like the head of an arrow.
//
// This style is hard to read: the happy path is buried at the deepest
// indentation level, and adding another check means wrapping everything
// in yet another `else`.
func join1(s1, s2 string, max int) (string, error) {
	if s1 == "" {
		return "", errors.New("s1 is empty")
	} else {
		if s2 == "" {
			return "", errors.New("s2 is empty")
		} else {
			concat, err := concatenate(s1, s2)
			if err != nil {
				return "", err
			} else {
				if len(concat) > max {
					return concat[:max], nil
				} else {
					return concat, nil
				}
			}
		}
	}
}

// join2 demonstrates the idiomatic Go style: guard clauses with early returns.
// Each invalid condition returns immediately, so the remaining code is the
// linear happy path at the left margin.
//
// Benefits over join1:
//   - Flat structure — no deep indentation
//   - Happy path reads top-to-bottom without jumping through `else` blocks
//   - Easy to extend: add another check as one more guard clause
func join2(s1, s2 string, max int) (string, error) {
	if s1 == "" {
		return "", errors.New("s1 is empty")
	}
	if s2 == "" {
		return "", errors.New("s2 is empty")
	}
	concat, err := concatenate(s1, s2)
	if err != nil {
		return "", err
	}
	if len(concat) > max {
		return concat[:max], nil
	}
	return concat, nil
}

// concatenate combines s1 and s2 with a single space separator.
// It returns an error if either input is empty, since there is nothing
// meaningful to join.
func concatenate(s1, s2 string) (string, error) {
	if s1 == "" || s2 == "" {
		return "", errors.New("concatenate: both inputs must be non-empty")
	}
	return s1 + " " + s2, nil
}

func main() {
	// join1 (arrow anti-pattern) and join2 (guard clauses) behave identically;
	// only the shape of the code differs. Exercise both.

	// Happy path: both inputs are non-empty.
	result, err := join1("hello", "world", 10)
	if err != nil {
		fmt.Println("join1 error:", err)
	} else {
		fmt.Printf("join1(%q, %q, %d) = %q\n", "hello", "world", 10, result) // join1("hello", "world", 10) = "hello worl"
	}

	result, err = join2("hello", "world", 10)
	if err != nil {
		fmt.Println("join2 error:", err)
	} else {
		fmt.Printf("join2(%q, %q, %d) = %q\n", "hello", "world", 10, result) // join2("hello", "world", 10) = "hello worl"
	}

	// Guard clause: s1 is empty, so both return immediately.
	// We only care about the error here, so discard the string result.
	_, err = join1("", "world", 10)
	if err != nil {
		fmt.Println("join1 error:", err) // join1 error: s1 is empty
	}

	_, err = join2("", "world", 10)
	if err != nil {
		fmt.Println("join2 error:", err) // join2 error: s1 is empty
	}
}
