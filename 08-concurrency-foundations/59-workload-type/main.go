package main

import (
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
)

// task simulates CPU-bound work on a chunk of data.
// It is intentionally expensive enough that spreading chunks across
// multiple workers can reduce total runtime — provided there are
// enough chunks to amortize goroutine and channel overhead.
func task(b []byte) int {
	var sum int
	for _, v := range b {
		sum += int(v)
	}
	// Xor-ing sum an even number of times.
	// Doesn't change sum (just an expensive computational operation).
	for i := range b {
		sum ^= int(b[i]) * 31
	}
	return sum
}

// dummyReader produces fixed-size chunks. In real code the reader could be
// a file, network connection, or any io.Reader. Note that io.Reader is not
// safe for concurrent use, so only one goroutine may call Read at a time.
type dummyReader struct {
	i int
}

// Read fills p with byte(c.i) on each call. Because c.i starts at 0, the
// first chunk is all zeros; each subsequent chunk is all 1s, then 2s, and so
// on until c.i reaches total, at which point Read returns io.EOF.
func (c *dummyReader) Read(p []byte) (n int, err error) {
	const total = 100
	if c.i >= total {
		return 0, io.EOF
	}
	for i := range p {
		p[i] = byte(c.i)
	}
	c.i++
	return len(p), nil
}

// read1 processes chunks sequentially.
// Best when work per chunk is cheap or ordering matters.
func read1(r io.Reader) (int, error) {
	count := 0
	for {
		b := make([]byte, 1024)
		n, err := r.Read(b)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return 0, err
		}
		// process the bytes read
		count += task(b[:n])
	}
	return count, nil
}

// read2 processes chunks with a fixed pool of worker goroutines.
// Useful when task() is CPU-bound and chunks are independent:
// the producer keeps filling the channel while workers crunch earlier chunks.
// Not helpful when task() is trivial — the coordination overhead dominates.
func read2(r io.Reader) (int, error) {
	var count int64
	wg := sync.WaitGroup{}
	workers := 10

	workerResults := make([]int64, workers)
	ch := make(chan []byte, workers)
	wg.Add(workers)
	for id := range workerResults {
		go func(workerID int) {
			defer wg.Done()
			var localSum int64
			for b := range ch {
				v := task(b)
				localSum += int64(v)
			}
			workerResults[workerID] = localSum
			atomic.AddInt64(&count, localSum)
		}(id)
	}

	// producer
	for {
		b := make([]byte, 1024)
		n, err := r.Read(b)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return 0, err
		}
		ch <- b[:n] // send the bytes read
	}

	close(ch)
	wg.Wait()
	for id, res := range workerResults {
		fmt.Printf("worker %d: %d\n", id, res)
	}
	return int(count), nil
}

func main() {
	fmt.Println("Sequential")
	res1, _ := read1(&dummyReader{})
	fmt.Println(res1)

	fmt.Println("------------------")

	fmt.Println("Parallel")
	res2, _ := read2(&dummyReader{})
	fmt.Println(res2)
}
