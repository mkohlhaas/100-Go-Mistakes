package main

import "testing"

const n = 1_000_000

var global map[int]struct{}

func BenchmarkMapWithoutSize(b *testing.B) {
	for b.Loop() {
		m := make(map[int]struct{})
		for j := range n {
			m[j] = struct{}{}
		}
		global = m
	}
}

func BenchmarkMapWithSize(b *testing.B) {
	for b.Loop() {
		m := make(map[int]struct{}, n)
		for j := range n {
			m[j] = struct{}{}
		}
		global = m
	}
}
