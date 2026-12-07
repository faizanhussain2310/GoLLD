// Solutions: Topic 10 — Goroutines
// Run: cd go-fundamentals && go run ./10-goroutines/solutions/
package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// --- Solution 1: Concurrent greeting with WaitGroup ---

func solution1() {
	fmt.Println("=== Solution 1: WaitGroup ===")

	var wg sync.WaitGroup
	counts := make([]int, 5) // track per-goroutine completion

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			d := time.Duration(rand.Intn(100)) * time.Millisecond
			time.Sleep(d)
			fmt.Printf("  goroutine %d done after %v\n", id, d)
			counts[id] = 1
		}(i) // pass i to avoid closure capture bug
	}

	wg.Wait()
	fmt.Printf("  all done — total completed: %d\n", sum(counts))
}

func sum(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// --- Solution 2: Worker pool ---

func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("  worker %d processing job %d\n", id, job)
		time.Sleep(5 * time.Millisecond) // simulate work
		results <- job * job             // square it
	}
}

func solution2() {
	fmt.Println("\n=== Solution 2: Worker Pool ===")

	jobs := make(chan int, 20)
	results := make(chan int, 20)

	var wg sync.WaitGroup

	// Start 3 workers
	for w := 1; w <= 3; w++ {
		wg.Add(1)
		go worker(w, jobs, results, &wg)
	}

	// Send 20 jobs
	for j := 1; j <= 20; j++ {
		jobs <- j
	}
	close(jobs) // signal workers: no more jobs

	// Wait for all workers to finish, then close results
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	var allResults []int
	for r := range results {
		allResults = append(allResults, r)
	}
	fmt.Printf("  collected %d results\n", len(allResults))
}

// --- Solution 3: First result wins ---

func fetchSource(ctx context.Context, id int, delay time.Duration) (string, error) {
	select {
	case <-time.After(delay):
		return fmt.Sprintf("result-from-source-%d", id), nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func firstResult(ctx context.Context, sources []func(context.Context) (string, error)) (string, error) {
	// Create a cancellable child context — cancel it when we get the first result.
	childCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	type outcome struct {
		result string
		err    error
	}

	ch := make(chan outcome, len(sources)) // buffered to avoid goroutine leaks

	for _, src := range sources {
		src := src // capture loop variable
		go func() {
			r, err := src(childCtx)
			ch <- outcome{r, err}
		}()
	}

	var lastErr error
	for range sources {
		o := <-ch
		if o.err == nil {
			cancel() // cancel all remaining sources
			return o.result, nil
		}
		lastErr = o.err
	}
	return "", lastErr
}

func solution3() {
	fmt.Println("\n=== Solution 3: First Result Wins ===")

	sources := []func(context.Context) (string, error){
		func(ctx context.Context) (string, error) { return fetchSource(ctx, 1, 30*time.Millisecond) },
		func(ctx context.Context) (string, error) { return fetchSource(ctx, 2, 50*time.Millisecond) },
		func(ctx context.Context) (string, error) { return fetchSource(ctx, 3, 100*time.Millisecond) },
	}

	// Case 1: 200ms timeout — source 1 (30ms) wins
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	r, err := firstResult(ctx, sources)
	fmt.Printf("  200ms timeout: result=%q err=%v\n", r, err)

	// Case 2: 20ms timeout — all sources cancelled
	ctx2, cancel2 := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel2()
	r2, err2 := firstResult(ctx2, sources)
	fmt.Printf("  20ms timeout:  result=%q err=%v\n", r2, err2)
}

func main() {
	solution1()
	solution2()
	solution3()
}
