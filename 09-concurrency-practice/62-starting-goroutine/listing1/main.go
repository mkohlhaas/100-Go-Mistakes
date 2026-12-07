package main

func main() {
	newWorker()

	// Run the application
}

func newWorker() {
	w := worker{}
	go w.run()
}

type worker struct { /* Some resources */
}

func (w worker) run() {}
