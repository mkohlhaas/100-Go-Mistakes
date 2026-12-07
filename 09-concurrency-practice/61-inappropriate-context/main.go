package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// -------- //
// Handlers //
// -------- //

// 1. Using the request context
func handler1(w http.ResponseWriter, r *http.Request) {
	response, err := doSomeTask(r.Context(), r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	go func() {
		err := publish(r.Context(), response) // ⚠️ publish will be cancelled when the request ends (client disconnects or handler returns)
		// Do something with err
		_ = err
	}()

	writeResponse(response)
}

// 2. Using Background context
func handler2(w http.ResponseWriter, r *http.Request) {
	response, err := doSomeTask(r.Context(), r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	go func() {
		err := publish(context.Background(), response) // 👍 will run even if handler2 finishes
		// Do something with err
		_ = err
	}()

	writeResponse(response)
}

// 3. Request context with custom detach context
func handler3(w http.ResponseWriter, r *http.Request) {
	response, err := doSomeTask(r.Context(), r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	go func() {
		err := publish(detach{ctx: r.Context()}, response) // 👍 will run even if handler3 finishes
		// Do something with err
		_ = err
	}()

	writeResponse(response)
}

// ------ //
// Detach //
// ------ //

// implements Context interface
type detach struct {
	ctx context.Context
}

func (d detach) Deadline() (time.Time, bool) {
	return time.Time{}, false
}

func (d detach) Done() <-chan struct{} {
	return nil
}

func (d detach) Err() error {
	return nil
}

func (d detach) Value(key any) any {
	return d.ctx.Value(key)
}

// ---------------------- //
// Functions with Context //
// ---------------------- //

func doSomeTask(ctx context.Context, r *http.Request) (string, error) {
	select {
	case <-time.After(50 * time.Millisecond):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	return fmt.Sprintf("processed %s", r.URL.Path), nil
}

func publish(ctx context.Context, response string) error {
	select {
	case <-time.After(200 * time.Millisecond):
	case <-ctx.Done():
		return ctx.Err()
	}
	log.Printf("published: %s", response)
	return nil
}

// --------------- //
// Helper Function //
// --------------- //

func writeResponse(response string) {
	log.Printf("responded: %s", response)
}

// ---- //
// Main //
// ---- //

func main() {
	// 1. Create a router (ServeMux) and register the three handlers.
	mux := http.NewServeMux()
	mux.HandleFunc("/handler1", handler1)
	mux.HandleFunc("/handler2", handler2)
	mux.HandleFunc("/handler3", handler3)

	// 2. Create the HTTP server. It listens on port 8080 and uses the mux above.
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// 3. Set up a context that is cancelled when you press Ctrl+C (SIGINT)
	//    or the process receives SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 4. Start the server in a background goroutine.
	//    ListenAndServe blocks forever, so it can't run on the main line;
	//    otherwise the program would never reach the shutdown code below.
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// 5. Block here until the context is cancelled (i.e., until Ctrl+C).
	<-ctx.Done()
	log.Println("shutting down...")

	// 6. Graceful shutdown: give in-flight requests up to 5 seconds to finish,
	//    then stop the server.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
	log.Println("server stopped")
}
