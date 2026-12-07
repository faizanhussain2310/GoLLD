// Topic 10: Goroutines — lightweight concurrency
//
// KEY CONCEPTS:
//   - go funcName() launches a goroutine
//   - Goroutines are NOT OS threads — multiplexed by Go's scheduler (M:N)
//   - ~2KB stack initially vs ~1MB for an OS thread → millions possible
//   - Main goroutine exiting kills all goroutines
//   - Goroutine leaks — blocked forever on channel/mutex
//   - context.WithCancel / context.WithTimeout for graceful shutdown
//   - WaitGroup for waiting on a known number of goroutines
//
// HOW TO RUN:
//   cd go-fundamentals && go run ./10-goroutines/
package main

import (
	"context"
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"time"
)

func main() {
	// --- Section: Basic Goroutine ---
	fmt.Println("=== Basic Goroutine ===")

	// Without synchronization, the main goroutine may exit before
	// the spawned goroutine runs.
	go sayHello("goroutine 1") // launched but may not run before main exits
	go sayHello("goroutine 2")

	// Sleep just enough to let goroutines run — NOT the real fix.
	// The real fix is WaitGroup or channels (shown below).
	time.Sleep(10 * time.Millisecond)

	// --- Section: WaitGroup — proper synchronization ---
	fmt.Println("\n=== WaitGroup ===")

	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1) // increment counter BEFORE launching goroutine
		go func(id int) {
			defer wg.Done() // decrement counter when goroutine finishes
			duration := time.Duration(rand.Intn(50)) * time.Millisecond
			time.Sleep(duration)
			fmt.Printf("goroutine %d finished after %v\n", id, duration)
		}(i) // pass i as argument to avoid closure bug
	}

	wg.Wait() // blocks until counter reaches 0
	fmt.Println("all goroutines finished")

	// --- Section: Goroutine count ---
	fmt.Println("\n=== Goroutine Count ===")
	fmt.Println("active goroutines:", runtime.NumGoroutine())
	// WHY: In production, monitoring goroutine count helps detect leaks.
	// A steadily growing goroutine count means goroutines are not being cleaned up.

	// --- Section: Goroutine per request pattern ---
	fmt.Println("\n=== Goroutine per Request Pattern ===")
	// This is exactly how your WebServer does: go s.handleConnection(conn)
	// Simulating a mini server:
	requests := []string{"req-A", "req-B", "req-C", "req-D"}
	var wg2 sync.WaitGroup
	for _, req := range requests {
		wg2.Add(1)
		go handleRequest(req, &wg2)
	}
	wg2.Wait()
	fmt.Println("all requests handled")

	// --- Section: Context for cancellation ---
	fmt.Println("\n=== Context for Cancellation ===")

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel() // always defer cancel to release resources

	result := fetchWithTimeout(ctx, 50*time.Millisecond) // fast — succeeds
	fmt.Println("fast fetch result:", result)

	ctx2, cancel2 := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel2()

	result2 := fetchWithTimeout(ctx2, 200*time.Millisecond) // slow — cancelled
	fmt.Println("slow fetch result:", result2)

	// --- Section: Context propagation ---
	fmt.Println("\n=== Context Propagation ===")
	// Context is passed as the FIRST argument to functions.
	// WHY: This is the universal cancellation signal in Go.
	// When a parent context is cancelled, all child contexts are cancelled too.
	parentCtx, parentCancel := context.WithCancel(context.Background())

	var wg3 sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg3.Add(1)
		go func(id int, ctx context.Context) {
			defer wg3.Done()
			doWork(ctx, id)
		}(i, parentCtx)
	}

	// Cancel after a short time — all workers stop
	time.Sleep(60 * time.Millisecond)
	fmt.Println("cancelling all workers...")
	parentCancel()
	wg3.Wait()
	fmt.Println("all workers stopped")

	// --- Section: Goroutine leak demonstration ---
	fmt.Println("\n=== Goroutine Leak (and how to avoid) ===")
	before := runtime.NumGoroutine()

	// A goroutine that blocks forever — a leak
	leakyDone := make(chan struct{})
	go func() {
		<-leakyDone // blocks forever if leakyDone is never closed
	}()

	time.Sleep(10 * time.Millisecond)
	after := runtime.NumGoroutine()
	fmt.Printf("goroutines: before=%d after=%d (1 leaked)\n", before, after)

	// Fix: always close the channel or use context to signal done
	close(leakyDone) // unblocks the goroutine — it can exit now
	time.Sleep(10 * time.Millisecond)
	fixed := runtime.NumGoroutine()
	fmt.Printf("goroutines after fix: %d\n", fixed)
}

// --- Section: Functions ---

func sayHello(name string) {
	fmt.Println("hello from", name)
}

func handleRequest(req string, wg *sync.WaitGroup) {
	defer wg.Done()
	// Simulate processing time
	time.Sleep(time.Duration(rand.Intn(30)) * time.Millisecond)
	fmt.Printf("handled %s\n", req)
}

// fetchWithTimeout simulates a network request that respects context cancellation.
// WHY: Real LLD code passes ctx to every I/O operation.
func fetchWithTimeout(ctx context.Context, delay time.Duration) string {
	result := make(chan string, 1)

	go func() {
		// Simulate slow operation
		time.Sleep(delay)
		result <- "data from server"
	}()

	select {
	case data := <-result:
		return data
	case <-ctx.Done():
		return fmt.Sprintf("cancelled: %v", ctx.Err())
	}
}

// doWork simulates work that can be cancelled via context.
func doWork(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("worker %d: context cancelled (%v)\n", id, ctx.Err())
			return
		default:
			// Simulate a unit of work
			time.Sleep(20 * time.Millisecond)
			fmt.Printf("worker %d: tick\n", id)
		}
	}
}
