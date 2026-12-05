package main

import (
	"strings"
	"testing"
)

// Larger input so the copy costs are measurable.
const input = "   hello, world!   "

// bigInput is ~1 MB so the copy cost of the string round-trip is visible.
var bigInput = strings.Repeat("   hello, world!   ", 50_000)

func BenchmarkGetBytes1(b *testing.B) { // []byte -> string -> []byte (two conversions)
	b.ReportAllocs()
	for b.Loop() {
		out, err := getBytes1(strings.NewReader(input))
		if err != nil {
			b.Fatal(err)
		}
		_ = out
	}
}

func BenchmarkGetBytes2(b *testing.B) { // []byte only (no conversions)
	b.ReportAllocs()
	for b.Loop() {
		out, err := getBytes2(strings.NewReader(input))
		if err != nil {
			b.Fatal(err)
		}
		_ = out
	}
}

func BenchmarkGetBytes1Big(b *testing.B) { // []byte -> string -> []byte on ~1 MB
	b.ReportAllocs()
	for b.Loop() {
		out, err := getBytes1(strings.NewReader(bigInput))
		if err != nil {
			b.Fatal(err)
		}
		_ = out
	}
}

func BenchmarkGetBytes2Big(b *testing.B) { // []byte only on ~1 MB
	b.ReportAllocs()
	for b.Loop() {
		out, err := getBytes2(strings.NewReader(bigInput))
		if err != nil {
			b.Fatal(err)
		}
		_ = out
	}
}
