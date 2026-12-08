package main

import (
	"fmt"
	"sync"
	"time"
)

// Listing1 - using a mutex
func Listing1() {
	type Donation struct {
		balance int
		mu      sync.Mutex
	}
	donation := &Donation{}

	// Listener goroutines — polling anti-pattern: unlock, sleep, re-lock.
	// Works, but burns CPU and is slow to react.
	f := func(goal int) {
		donation.mu.Lock()
		for donation.balance < goal {
			donation.mu.Unlock()
			time.Sleep(time.Millisecond * 10)
			donation.mu.Lock()
		}
		fmt.Printf("$%d goal reached\n", donation.balance)
		donation.mu.Unlock()
	}
	go f(2)
	go f(5)

	// Updater goroutine
	go func() {
		for {
			time.Sleep(300 * time.Millisecond)
			donation.mu.Lock()
			donation.balance++
			donation.mu.Unlock()
		}
	}()
}

// Listing2 - using a channel
func Listing2() {
	type Donation struct {
		balance int
		ch      chan int
	}

	donation := &Donation{ch: make(chan int)}

	// Listener goroutines
	f := func(goal int) {
		for balance := range donation.ch {
			if balance >= goal {
				fmt.Printf("$%d goal reached\n", balance)
				return
			}
		}
	}
	go f(2)
	go f(5)

	// Updater goroutine
	for {
		time.Sleep(300 * time.Millisecond)
		donation.balance++
		donation.ch <- donation.balance
	}
}

// Listing3 - using sync.Cond
func Listing3() {
	type Donation struct {
		balance int
		cond    *sync.Cond
	}

	donation := &Donation{
		cond: sync.NewCond(&sync.Mutex{}),
	}

	// Listener goroutines
	f := func(goal int) {
		donation.cond.L.Lock()
		for donation.balance < goal {
			donation.cond.Wait() // atomically unlocks cond.L and suspends; on wake (via cond.Broadcast/cond.Signal), re-locks cond.L and continues the for loop
		}
		fmt.Printf("%d$ goal reached\n", donation.balance)
		donation.cond.L.Unlock()
	}
	go f(2)
	go f(5)

	// Updater goroutine
	for {
		time.Sleep(300 * time.Millisecond)
		donation.cond.L.Lock()
		donation.balance++
		donation.cond.L.Unlock()
		donation.cond.Broadcast()
	}
}

func main() {
	fmt.Println("Press Ctrl+C for ending the program!")

	// Listing1() // polling anti-pattern
	// Listing2() // channel notification
	Listing3() // sync.Cond (recommended)
}
