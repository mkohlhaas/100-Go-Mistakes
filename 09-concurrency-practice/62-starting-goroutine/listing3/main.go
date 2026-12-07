package main

func main() {
	w := newWorker()
	defer w.Close()

	// Run the application
}

func newWorker() worker {
	w := worker{}
	go w.run()
	return w
}

type worker struct { /* Some resources */
}

func (w worker) run() {}

func (w worker) Close() {
	// Close the resources
}
