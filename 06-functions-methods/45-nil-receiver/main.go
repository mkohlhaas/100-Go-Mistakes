package main

import (
	"errors"
	"log"
	"strings"
)

// ---------- //
// MultiError //
// ---------- //

type MultiError struct {
	errs []string
}

func (m *MultiError) Add(err error) {
	m.errs = append(m.errs, err.Error())
}

func (m *MultiError) Error() string {
	return strings.Join(m.errs, ";")
}

// -------- //
// Customer //
// -------- //

type Customer struct {
	Age  int
	Name string
}

// Validate1 is buggy
func (c Customer) Validate1() error {
	var m *MultiError

	if c.Age < 0 {
		m = &MultiError{}
		m.Add(errors.New("age is negative"))
	}
	if c.Name == "" {
		if m == nil {
			m = &MultiError{}
		}
		m.Add(errors.New("name is nil"))
	}

	return m // ⚠️ returns a typed nil
}

// Validate2 is correct
func (c Customer) Validate2() error {
	var m *MultiError

	if c.Age < 0 {
		m = &MultiError{}
		m.Add(errors.New("age is negative"))
	}
	if c.Name == "" {
		if m == nil {
			m = &MultiError{}
		}
		m.Add(errors.New("name is nil"))
	}

	if m != nil {
		return m
	}

	return nil // 👍 returns truly nil
}

// Validate3 is the most idiomatic fix
//
// Collect the messages in a plain slice first, and only construct the
// concrete *MultiError at the end if there is actually something to report.
// That way a typed nil pointer never gets a chance to flow into the error
// interface, so callers can safely use `if err != nil` and staticcheck stays
// happy (no SA4023).
func (c Customer) Validate3() error {
	var errs []string

	if c.Age < 0 {
		errs = append(errs, "age is negative")
	}
	if c.Name == "" {
		errs = append(errs, "name is nil")
	}

	if len(errs) == 0 {
		return nil // 👍 bare nil → interface is truly nil
	}

	return &MultiError{errs: errs}
}

func main() {
	customer := Customer{Age: 33, Name: "John"}
	if err := customer.Validate3(); err != nil {
		log.Fatalf("customer is invalid: %v", err)
	}
}
