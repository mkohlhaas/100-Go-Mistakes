package main

import (
	"fmt"
	"sync"
)

// Listing1 - without spare capacity
func Listing1() {
	s := make([]int, 1) // len = 1, cap = 1
	fmt.Println(s)

	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			s1 := append(s, 1)
			fmt.Println(s1)
		})
	}
	wg.Wait()
}

// Listing2 - ⚠️ with spare capacity (-> data race)
func Listing2() {
	s := make([]int, 0, 1) // len = 1, cap = 1
	fmt.Println(s)

	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			s1 := append(s, 1)
			fmt.Println(s1)
		})
	}
	wg.Wait()
}

// Listing3 - using copies
func Listing3() {
	s := make([]int, 0, 1) // len = 0, cap = 1
	fmt.Println(s)

	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			sCopy := make([]int, len(s), cap(s))
			copy(sCopy, s)

			s1 := append(sCopy, 1)
			fmt.Println(s1)
		})
	}
	wg.Wait()
}

// Listing4 - serialize appends with a sync.Mutex
func Listing4() {
	var mu sync.Mutex
	s := make([]int, 0, 1)
	fmt.Println(s)

	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			mu.Lock()
			s = append(s, 1)
			fmt.Println(s)
			mu.Unlock()
		})
	}
	wg.Wait()
}

// Listing5 -funnel values through a channel to a single appending goroutine
func Listing5() {
	ch := make(chan int)
	done := make(chan struct{})
	s := make([]int, 0, 1)
	fmt.Println(s)

	go func() {
		for v := range ch {
			s = append(s, v)
			fmt.Println(s)
		}
		close(done)
	}()

	ch <- 1
	ch <- 1
	close(ch)

	<-done
	fmt.Println("final:", s)
}

func main() {
	fmt.Println("=== listing1: appending to a shared slice (no spare capacity) ===")
	Listing1()

	fmt.Println("=== listing2: appending to a shared slice (spare capacity) ===")
	Listing2() // ⚠️ data race (expected)

	fmt.Println("=== listing3: appending to private copies ===")
	Listing3()

	fmt.Println("=== listing4: serializing appends with a sync.Mutex ===")
	Listing4()

	fmt.Println("=== listing5: funneling values through a channel ===")
	Listing5()
}
