package main

import (
	"fmt"
	"maps"
	"sync"
)

type Cache struct {
	mu       sync.RWMutex
	balances map[string]float64
}

func (c *Cache) AddBalance(id string, balance float64) {
	c.mu.Lock()
	c.balances[id] = balance
	c.mu.Unlock()
}

// ⚠️ not safe
func (c *Cache) averageBalance1() float64 {
	c.mu.RLock()
	balances := c.balances
	c.mu.RUnlock()

	sum := 0.
	for _, balance := range balances {
		sum += balance
	}
	return sum / float64(len(balances)) // division by 0 (= NaN) doesn't crash in Go
}

// safe, but might hold the read lock longer than necessary
func (c *Cache) averageBalance2() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()

	sum := 0.
	for _, balance := range c.balances {
		sum += balance
	}
	return sum / float64(len(c.balances))
}

// 👍 copy map before iterating over it
func (c *Cache) averageBalance3() float64 {
	c.mu.RLock()
	m := make(map[string]float64, len(c.balances))
	maps.Copy(m, c.balances)
	c.mu.RUnlock()

	sum := 0.
	for _, balance := range m {
		sum += balance
	}
	return sum / float64(len(m))
}

func main() {
	c := Cache{
		balances: make(map[string]float64),
	}
	c.AddBalance("1", 1.0)
	c.AddBalance("2", 3.0)
	fmt.Println(c.averageBalance1()) // Output: 2
	fmt.Println(c.averageBalance2()) // Output: 2
	fmt.Println(c.averageBalance3()) // Output: 2
}
