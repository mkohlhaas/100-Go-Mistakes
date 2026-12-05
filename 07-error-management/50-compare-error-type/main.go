package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"text/tabwriter"
)

// --------------- //
// Transient Error //
// --------------- //

type transientError struct {
	err error
}

func (t transientError) Error() string {
	return fmt.Sprintf("transient error: %v", t.err)
}

// --------------------------------------- //
// Error Handling Version 1: ⚠️ type switch //
// --------------------------------------- //

// handler1 uses a type switch — breaks when the error is wrapped.
func handler1(w http.ResponseWriter, r *http.Request) {
	transactionID := r.URL.Query().Get("transaction")

	amount, err := getTransactionAmount1(transactionID)
	if err != nil {
		switch err := err.(type) { // ⚠️ type switch (can't resolve wrapped error)
		case transientError:
			http.Error(w, err.Error(), http.StatusServiceUnavailable) // HTTP 503 — never reached: transientError is wrapped by %w
		default:
			http.Error(w, err.Error(), http.StatusBadRequest) // HTTP 400 — catches everything, including wrapped transient errors
		}
		return
	}

	_ = amount
}

func getTransactionAmount1(transactionID string) (float32, error) {
	if len(transactionID) != 5 {
		return 0, fmt.Errorf("id is invalid: %s", transactionID)
	}

	amount, err := getTransactionAmountFromDB1(transactionID)
	if err != nil {
		return 0, fmt.Errorf("failed to get transaction %s: %w", transactionID, err) // wrapping the transient error
	}
	return amount, nil
}

// returns a transientError when id = "trans"
func getTransactionAmountFromDB1(transactionID string) (float32, error) {
	if transactionID == "trans" {
		return 0, transientError{err: fmt.Errorf("db unavailable")}
	}
	return 0, nil
}

// ------------------------------------- //
// Error Handling Version 2: 👍 errors.As //
// ------------------------------------- //

// handler2 uses errors.As — walks the wrapped chain correctly.
func handler2(w http.ResponseWriter, r *http.Request) {
	transactionID := r.URL.Query().Get("transaction")

	amount, err := getTransactionAmount2(transactionID)
	if err != nil {
		if errors.As(err, &transientError{}) { // 👍 using errors.As
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
		} else {
			http.Error(w, err.Error(), http.StatusBadRequest)
		}
		return
	}

	_ = amount
}

func getTransactionAmount2(transactionID string) (float32, error) {
	if len(transactionID) != 5 {
		return 0, fmt.Errorf("id is invalid: %s", transactionID)
	}

	amount, err := getTransactionAmountFromDB2(transactionID)
	if err != nil {
		return 0, fmt.Errorf("failed to get transaction %s: %w", transactionID, err) // wrapping the transient error
	}
	return amount, nil
}

func getTransactionAmountFromDB2(id string) (float32, error) {
	if id == "trans" {
		return 0, transientError{err: fmt.Errorf("db unavailable")}
	}
	return 0, nil
}

// ---- //
// Main //
// ---- //

func main() {
	cases := []struct {
		name  string
		id    string
		want1 int
		want2 int
	}{
		{"invalid id", "abc", http.StatusBadRequest, http.StatusBadRequest}, // the easy error case
		{"valid id", "abcde", http.StatusOK, http.StatusOK},
		{"valid id, but transient db error", "trans", http.StatusServiceUnavailable, http.StatusServiceUnavailable},
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	print := func(format string, args ...any) {
		if _, err := fmt.Fprintf(w, format, args...); err != nil {
			panic(err)
		}
	}
	print("Transaction ID\thandler1 (type switch)\thandler2 (errors.As)\tComment\n")
	print("%s\t%s\t%s\t%s\n", strings.Repeat("-", 14), strings.Repeat("-", 22), strings.Repeat("-", 20), strings.Repeat("-", 32))

	for _, c := range cases {
		got1 := callHandler(handler1, c.id)
		got2 := callHandler(handler2, c.id)
		header := fmt.Sprintf("%q", c.id)
		print("%s\t%d%s\t%d%s\t%s\n", header, got1, mark(got1, c.want1), got2, mark(got2, c.want2), c.name)
	}
	if err := w.Flush(); err != nil {
		panic(err)
	}
}

func callHandler(h http.HandlerFunc, id string) int {
	req := httptest.NewRequest("GET", "/?transaction="+id, nil)
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec.Code
}

func mark(got, want int) string {
	if got == want {
		return " ✓"
	}
	return " ✗"
}
