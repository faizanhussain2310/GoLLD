// Topic 12: sync Primitives — race-free concurrent code
//
// KEY CONCEPTS:
//   - sync.Mutex: exclusive lock — one writer OR one reader at a time
//   - sync.RWMutex: concurrent reads OR exclusive write
//   - sync.WaitGroup: wait for N goroutines to finish
//   - sync.Once: guaranteed single execution
//   - atomic: lock-free operations for numeric types
//   - Data race detector: go run -race
//
// WHEN TO USE WHAT:
//   - Simple shared counter/flag → atomic
//   - Struct with multiple fields → Mutex/RWMutex
//   - Mostly reads, occasional writes → RWMutex
//   - Wait for goroutines → WaitGroup
//   - One-time init → sync.Once
//   - Communication between goroutines → channels (prefer over shared state)
//
// HOW TO RUN:
//   cd go-fundamentals && go run ./12-sync-primitives/
//   To check for races: go run -race ./12-sync-primitives/
package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	// --- Section: Mutex — thread-safe counter ---
	fmt.Println("=== sync.Mutex ===")

	counter := &SafeCounter{}
	var wg sync.WaitGroup

	// Launch 100 goroutines each incrementing 1000 times
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				counter.Increment()
			}
		}()
	}
	wg.Wait()
	fmt.Println("SafeCounter final value:", counter.Value()) // must be 100,000

	// --- Section: What happens WITHOUT mutex (data race) ---
	fmt.Println("\n=== Unsafe Counter (data race) ===")
	// Run with -race flag to detect this: go run -race ./12-sync-primitives/
	// We use a small count here to avoid making the example too slow
	unsafeCount := 0
	var wg2 sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			for j := 0; j < 100; j++ {
				unsafeCount++ // DATA RACE: multiple goroutines read-modify-write concurrently
			}
		}()
	}
	wg2.Wait()
	fmt.Printf("unsafeCount: %d (expected 1000, may differ due to race)\n", unsafeCount)

	// --- Section: RWMutex — read-heavy cache ---
	fmt.Println("\n=== sync.RWMutex ===")

	cache := NewCache()

	// Write a few entries
	cache.Set("user:1", "Alice")
	cache.Set("user:2", "Bob")

	// Read concurrently — multiple goroutines can read simultaneously
	var wg3 sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg3.Add(1)
		go func(id int) {
			defer wg3.Done()
			val, ok := cache.Get("user:1")
			fmt.Printf("reader %d: user:1 = %v (found: %v)\n", id, val, ok)
		}(i)
	}
	wg3.Wait()

	// --- Section: WaitGroup patterns ---
	fmt.Println("\n=== sync.WaitGroup Patterns ===")

	// Pattern: Add before launching, Done via defer, Wait at the end
	results := make([]string, 3)
	var wg4 sync.WaitGroup
	tasks := []struct {
		id    int
		work  string
		delay time.Duration
	}{
		{0, "task-A", 30 * time.Millisecond},
		{1, "task-B", 10 * time.Millisecond},
		{2, "task-C", 20 * time.Millisecond},
	}

	for _, t := range tasks {
		wg4.Add(1)
		go func(id int, work string, delay time.Duration) {
			defer wg4.Done()
			time.Sleep(delay)
			results[id] = fmt.Sprintf("done: %s", work)
		}(t.id, t.work, t.delay)
	}
	wg4.Wait()
	fmt.Println("results:", results)

	// --- Section: sync.Once ---
	fmt.Println("\n=== sync.Once ===")

	// singleton demonstrates Once: the init function runs exactly once
	// even when called from multiple goroutines simultaneously.
	db := &LazyDB{}

	var wg5 sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg5.Add(1)
		go func() {
			defer wg5.Done()
			conn := db.Connection()
			_ = conn
		}()
	}
	wg5.Wait()
	// "initializing DB connection" should print exactly once

	// --- Section: atomic operations ---
	fmt.Println("\n=== sync/atomic ===")

	var atomicCounter int64

	var wg6 sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg6.Add(1)
		go func() {
			defer wg6.Done()
			atomic.AddInt64(&atomicCounter, 1) // lock-free increment
		}()
	}
	wg6.Wait()
	fmt.Println("atomic counter:", atomic.LoadInt64(&atomicCounter)) // must be 1000

	// WHY atomic vs mutex:
	// atomic is faster for single numeric operations.
	// mutex is needed when you have multiple fields to update atomically.
	fmt.Println("\natomic vs mutex rule:")
	fmt.Println("  Single numeric field → atomic.AddInt64 / atomic.LoadInt64")
	fmt.Println("  Struct with multiple fields → sync.Mutex")
}

// --- Section: Type Definitions ---

// SafeCounter is a thread-safe counter using sync.Mutex.
// WHY pointer receiver: mu must not be copied (it contains internal state).
// RULE: Any struct containing sync.Mutex or sync.RWMutex must ALWAYS use pointer receivers.
type SafeCounter struct {
	mu    sync.Mutex
	value int
}

func (c *SafeCounter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock() // ALWAYS defer Unlock immediately after Lock
	c.value++
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

// Cache uses RWMutex — allows concurrent reads, exclusive writes.
// WHY RWMutex: reads are far more frequent than writes in a cache.
// NOTE: This is exactly the pattern in circuit-breaker implementations.
type Cache struct {
	mu    sync.RWMutex
	store map[string]string
}

func NewCache() *Cache {
	return &Cache{store: make(map[string]string)}
}

// Get uses RLock — multiple goroutines can read simultaneously.
func (c *Cache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	val, ok := c.store[key]
	return val, ok
}

// Set uses Lock — exclusive access required for writes.
func (c *Cache) Set(key, val string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[key] = val
}

// LazyDB uses sync.Once to initialize exactly once.
// WHY: Lazy initialization avoids the cost of connecting to DB at startup
// if the connection may never be needed.
type LazyDB struct {
	once sync.Once
	conn string // represents a DB connection
}

func (db *LazyDB) Connection() string {
	db.once.Do(func() {
		// This runs exactly once, even with concurrent callers
		fmt.Println("  initializing DB connection...")
		time.Sleep(10 * time.Millisecond) // simulate slow init
		db.conn = "db://localhost:5432/mydb"
	})
	return db.conn
}
