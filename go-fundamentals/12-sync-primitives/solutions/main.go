// Solutions: Topic 12 — sync Primitives
// Run: cd go-fundamentals && go run ./12-sync-primitives/solutions/
// Run with race detector: go run -race ./12-sync-primitives/solutions/
package main

import (
	"fmt"
	"sync"
)

// --- Solution 1: Thread-safe Counter ---

type Counter struct {
	mu    sync.Mutex
	value int
}

func (c *Counter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

func (c *Counter) Decrement() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value--
}

func (c *Counter) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value = 0
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

func solution1() {
	fmt.Println("=== Solution 1: Thread-safe Counter ===")

	counter := &Counter{}
	var wg sync.WaitGroup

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
	fmt.Printf("  final value: %d (expected 100000)\n", counter.Value())
	fmt.Println("  PASS:", counter.Value() == 100_000)
}

// --- Solution 2: Thread-safe generic Cache ---

type Cache[K comparable, V any] struct {
	mu    sync.RWMutex
	store map[K]V
}

func NewCache[K comparable, V any]() *Cache[K, V] {
	return &Cache[K, V]{store: make(map[K]V)}
}

func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.store[key]
	return v, ok
}

func (c *Cache[K, V]) Set(key K, val V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.store[key] = val
}

func (c *Cache[K, V]) Delete(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.store, key)
}

func (c *Cache[K, V]) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.store)
}

func solution2() {
	fmt.Println("\n=== Solution 2: Generic Cache ===")

	cache := NewCache[string, int]()
	cache.Set("a", 1)
	cache.Set("b", 2)
	cache.Set("c", 3)

	var wg sync.WaitGroup

	// 20 concurrent readers
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cache.Get("a")
			cache.Get("b")
		}()
	}

	// 5 concurrent writers
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("writer-%d", id)
			cache.Set(key, id*10)
		}(i)
	}

	wg.Wait()
	fmt.Printf("  final cache size: %d\n", cache.Len())
	fmt.Println("  no races detected (run with -race to verify)")
}

// --- Solution 3: Singleton via sync.Once ---

type Config struct {
	DSN      string
	MaxConns int
	Debug    bool
}

var (
	once         sync.Once
	globalConfig *Config
)

func GetConfig() *Config {
	once.Do(func() {
		fmt.Println("  loading config...") // should print exactly once
		globalConfig = &Config{
			DSN:      "postgres://localhost:5432/mydb",
			MaxConns: 10,
			Debug:    true,
		}
	})
	return globalConfig
}

func solution3() {
	fmt.Println("\n=== Solution 3: Singleton via Once ===")

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cfg := GetConfig()
			_ = cfg
		}()
	}
	wg.Wait()
	fmt.Printf("  config: DSN=%s MaxConns=%d Debug=%v\n",
		globalConfig.DSN, globalConfig.MaxConns, globalConfig.Debug)
}

func main() {
	solution1()
	solution2()
	solution3()
}
