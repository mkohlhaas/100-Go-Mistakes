package main

import (
	"context"
	"log"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	newWorker(ctx)

	// Run the application
}

func newWorker(ctx context.Context) {
	w := worker{}
	_ = w.run1(ctx)

	go func() {
		if err := w.run2(ctx); err != nil {
			log.Println("worker:", err)
		}
	}()
}

type worker struct { /* Some resources */
}

func (w worker) run1(ctx context.Context) error {
	select {
	case <-time.After(5 * time.Second):
	case <-ctx.Done():
		return ctx.Err()
	}
	log.Printf("done1")
	return nil
}

// Note: time.After leaks the timer if ctx is canceled before it fires.
// The runtime holds a reference to the timer until it fires, so it is not
// garbage collected right away.
//
// In production, prefer time.NewTimer and call
// Stop() on the cancel path; once stopped, the timer has no references and
// can be garbage collected immediately.
func (w worker) run2(ctx context.Context) error {
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()

	select {
	case <-timer.C:
		log.Printf("done2")
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
