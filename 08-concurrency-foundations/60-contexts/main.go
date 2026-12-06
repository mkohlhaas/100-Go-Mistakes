package main

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// -------- //
// Timeouts //
// -------- //

const (
	publishTimeout   = 4 * time.Second        // that's the time the publisher has available for publishing
	slowWorkDuration = 5 * time.Second        // will timeout
	mockWorkDuration = 500 * time.Millisecond // won't timeout
)

// FlightPosition is a position received from a radar, shared with other
// applications that are only interested in the latest position.
type FlightPosition struct {
	Lat float32
	Lng float32
}

type publisher interface {
	Publish(ctx context.Context, position FlightPosition) error
}

type publishHandler struct {
	pub publisher
}

func (h publishHandler) publishPosition(position FlightPosition) error {
	ctx, cancel := context.WithTimeout(context.Background(), publishTimeout)
	defer cancel()
	return h.pub.Publish(ctx, position)
}

// -------------- //
// Context Values //
// -------------- //

type key string

const isValidHostKey key = "isValidHost"

// enriches context with a value (the host name)
func checkValidHost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		validHost := r.Host == "acme"
		ctx := context.WithValue(r.Context(), isValidHostKey, validHost)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// ------------ //
// Cancellation //
// ------------ //

func handler(ctx context.Context, ch chan Message) error {
	for {
		select {
		case msg := <-ch:
			// Do something with msg
			_ = msg
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

type Message struct{}

// -------------- //
// Mock Publisher //
// -------------- //

type mockPublisher struct{}

func (m mockPublisher) Publish(ctx context.Context, position FlightPosition) error {
	_ = position
	// Simulate work that respects the context deadline
	select {
	case <-time.After(mockWorkDuration):
		return nil // work finished before the deadline
	case <-ctx.Done():
		return ctx.Err() // cancelled or timed out before work finished
	}
}

// -------------- //
// Slow Publisher //
// -------------- //

type slowPublisher struct {
	workTime time.Duration
}

func (s slowPublisher) Publish(ctx context.Context, position FlightPosition) error {
	_ = position
	// Simulate slow work that exceeds the context deadline
	select {
	case <-time.After(s.workTime):
		return nil // work finished before the deadline
	case <-ctx.Done():
		return ctx.Err() // cancelled or timed out before work finished
	}
}

// ---- //
// Main //
// ---- //

func main() {
	// ------------------ //
	// 1. Timeout context //
	// ------------------ //

	// mock publisher
	h := publishHandler{pub: mockPublisher{}}
	pos := FlightPosition{Lat: 48.8566, Lng: 2.3522}
	if err := h.publishPosition(pos); err != nil {
		fmt.Println("publishPosition failed:", err)
		return
	}
	fmt.Println("publishPosition succeeded") // <- ✓

	// -------------------------------- //
	// 1b. Timeout context (timing out) //
	// -------------------------------- //

	// slow publisher
	slowH := publishHandler{pub: slowPublisher{workTime: slowWorkDuration}}
	if err := slowH.publishPosition(pos); err != nil {
		fmt.Println("slowPublisher timed out:", err) // <- context deadline exceeded
	}

	// ----------------------- //
	// 2. Request-scoped value //
	// ----------------------- //

	_ = checkValidHost(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	// -------------------------------------------------------------------- //
	// 3. Demonstrate ctx.Done() being checked: cancel before work finishes //
	// -------------------------------------------------------------------- //

	cancelCtx, cancelCtxFn := context.WithCancel(context.Background())
	cancelCtxFn()
	err := mockPublisher{}.Publish(cancelCtx, pos)
	if err != nil {
		fmt.Println("manual cancel returned:", err) // <- context canceled
	}

	// --------------------------- //
	// 4. Cancellation propagation //
	// --------------------------- //

	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan Message)
	done := make(chan error, 1)
	go func() {
		done <- handler(ctx, ch)
	}()
	cancel()
	if err := <-done; err != nil {
		fmt.Println("handler returned:", err) // <- context canceled
	}
}

// Output:
// publishPosition succeeded
// slowPublisher timed out: context deadline exceeded
// manual cancel returned: context canceled
// handler returned: context canceled
