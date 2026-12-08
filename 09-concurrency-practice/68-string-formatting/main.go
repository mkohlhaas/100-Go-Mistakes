package main

import (
	"fmt"
	"sync"
)

func main() {
	customer := Customer{}
	_ = customer.UpdateAge2(-1) // doesn't deadlock
	_ = customer.UpdateAge3(-1) // doesn't deadlock
	_ = customer.UpdateAge1(-1) // deadlocks
}

type Customer struct {
	mutex sync.RWMutex
	id    string
	age   int
}

func (c *Customer) String() string {
	c.mutex.RLock() // read lock
	defer c.mutex.RUnlock()
	return fmt.Sprintf("id %s, age %d", c.id, c.age)
}

// compiler trick to see what Customer implements
var (
	_ fmt.Stringer = (*Customer)(nil) // compiles only if *Customer has String() string
	// _ error        = (*Customer)(nil) // compiles only if *Customer has Error() string
)

// UpdateAge1 - %v inside lock 👎
func (c *Customer) UpdateAge1(age int) error {
	fmt.Println("UpdateAge1: 👎")
	c.mutex.Lock() // read-write lock
	defer c.mutex.Unlock()

	if age < 0 {
		return fmt.Errorf("age should be positive for customer %v", c) // ⚠️ deadlock
	}

	c.age = age
	return nil
}

// UpdateAge2 - %v outside lock 👍
func (c *Customer) UpdateAge2(age int) error {
	fmt.Println("UpdateAge2: 👍")
	if age < 0 {
		return fmt.Errorf("age should be positive for customer %v", c)
	}

	c.mutex.Lock()
	defer c.mutex.Unlock()

	c.age = age
	return nil
}

// UpdateAge3 - %s inside lock 👍
func (c *Customer) UpdateAge3(age int) error {
	fmt.Println("UpdateAge3: 👍")
	c.mutex.Lock() // read-write lock
	defer c.mutex.Unlock()

	if age < 0 {
		return fmt.Errorf("age should be positive for customer id %s", c.id) // 👍 not locking again
	}

	c.age = age
	return nil
}
