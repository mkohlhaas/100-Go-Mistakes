package main

import (
	"sync"
)

// ------------ //
// WordCounter1 //
// ------------ //

type WordCounter1 struct {
	counters map[string]int
	mu       sync.Mutex // ⚠️ bad
}

func NewWordCounter1() WordCounter1 {
	return WordCounter1{counters: map[string]int{}}
}

// Increment ⚠️ passes lock by value — copying the struct copies the mutex,
// so each call locks a different mutex and there is no mutual exclusion.
func (c WordCounter1) Increment(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counters[name]++
}

// ------------ //
// WordCounter2 //
// ------------ //

type WordCounter2 struct {
	counters map[string]int
	mu       *sync.Mutex // 👍 good
}

func NewWordCounter2() WordCounter2 {
	return WordCounter2{
		mu:       &sync.Mutex{},
		counters: map[string]int{},
	}
}

// Increment — pass by pointer receiver, so all calls lock the shared mutex.
func (c *WordCounter2) Increment(name string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counters[name]++
}

// ---- //
// Main //
// ---- //

func main() {
	{
		wordCounter := NewWordCounter1()

		go func() {
			wordCounter.Increment("foo")
		}()

		go func() {
			wordCounter.Increment("bar")
		}()
	}

	{
		wordCounter := NewWordCounter2()

		go func() {
			wordCounter.Increment("foo")
		}()

		go func() {
			wordCounter.Increment("bar")
		}()
	}
}
