package main

import (
	"context"
	"sync"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	w := newWorker(ctx)
	defer w.close()

	// Run the application
}

type worker struct {
	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	/* Some resources */
	// ...
}

func newWorker(ctx context.Context) *worker {
	ctx, cancel := context.WithCancel(ctx)
	w := &worker{
		ctx:    ctx,
		cancel: cancel,
	}
	w.wg.Add(1)
	go w.run()
	return w
}

func (w *worker) run() {
	defer w.wg.Done()

	// Do work until the context is cancelled.
	<-w.ctx.Done()
}

func (w *worker) close() {
	// 1. Ask the goroutine to stop.
	w.cancel()
	// 2. Wait for it to actually exit before releasing resources.
	w.wg.Wait()
	// 3. Close the resources.
}
