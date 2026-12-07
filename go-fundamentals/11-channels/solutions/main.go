// Solutions: Topic 11 — Channels
// Run: cd go-fundamentals && go run ./11-channels/solutions/
package main

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

// --- Solution 1: Producer/Consumer with buffered channel ---

func solution1() {
	fmt.Println("=== Solution 1: Producer/Consumer ===")

	ch := make(chan int, 5)
	counts := make([]int, 3) // track items per consumer
	var mu sync.Mutex
	var wg sync.WaitGroup

	// 3 consumers
	for id := 0; id < 3; id++ {
		wg.Add(1)
		go func(cid int) {
			defer wg.Done()
			for item := range ch {
				fmt.Printf("  consumer-%d got item %d\n", cid, item)
				mu.Lock()
				counts[cid]++
				mu.Unlock()
				time.Sleep(5 * time.Millisecond) // simulate work
			}
		}(id)
	}

	// Producer
	for i := 1; i <= 20; i++ {
		ch <- i
		time.Sleep(2 * time.Millisecond)
	}
	close(ch) // signal consumers: no more items

	wg.Wait()
	fmt.Printf("  items processed: consumer-0=%d consumer-1=%d consumer-2=%d\n",
		counts[0], counts[1], counts[2])
}

// --- Solution 2: Timeout wrapper ---

var ErrTimeout = errors.New("operation timed out")

func withTimeout(fn func() string, d time.Duration) (string, error) {
	resultCh := make(chan string, 1) // buffered: prevents goroutine leak on timeout
	go func() {
		resultCh <- fn()
	}()
	select {
	case r := <-resultCh:
		return r, nil
	case <-time.After(d):
		return "", ErrTimeout
	}
}

func solution2() {
	fmt.Println("\n=== Solution 2: Timeout wrapper ===")

	fast := func() string {
		time.Sleep(10 * time.Millisecond)
		return "fast result"
	}

	slow := func() string {
		time.Sleep(200 * time.Millisecond)
		return "slow result"
	}

	r, err := withTimeout(fast, 50*time.Millisecond)
	fmt.Printf("  fast(10ms) with 50ms timeout: %q, err=%v\n", r, err)

	r, err = withTimeout(slow, 50*time.Millisecond)
	fmt.Printf("  slow(200ms) with 50ms timeout: %q, err=%v\n", r, err)
}

// --- Solution 3: Number pipeline ---

func generate(nums ...int) <-chan int {
	out := make(chan int)
	go func() {
		for _, n := range nums {
			out <- n
		}
		close(out)
	}()
	return out
}

func filter(in <-chan int, predicate func(int) bool) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			if predicate(n) {
				out <- n
			}
		}
		close(out)
	}()
	return out
}

func transform(in <-chan int, fn func(int) int) <-chan int {
	out := make(chan int)
	go func() {
		for n := range in {
			out <- fn(n)
		}
		close(out)
	}()
	return out
}

func collect(in <-chan int) []int {
	var result []int
	for n := range in {
		result = append(result, n)
	}
	return result
}

func solution3() {
	fmt.Println("\n=== Solution 3: Pipeline ===")

	// Chain: generate(1..10) → filter(even) → transform(square) → collect
	nums := generate(1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
	evens := filter(nums, func(n int) bool { return n%2 == 0 })
	squares := transform(evens, func(n int) int { return n * n })
	result := collect(squares)

	fmt.Println("  pipeline result:", result) // [4 16 36 64 100]
}

func main() {
	solution1()
	solution2()
	solution3()
}
