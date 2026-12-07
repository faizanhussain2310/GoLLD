package main

import (
	"fmt"
	"sync"
	"time"
)

type profile struct {
	Name string
	Age  int
}

func main() {
	fmt.Println("=== Phase 1: happy path + LRU eviction ===")
	lruDemo()

	fmt.Println("\n=== Phase 2: error paths ===")
	errorDemo()

	fmt.Println("\n=== Phase 3: TTL ===")
	ttlDemo()

	fmt.Println("\n=== Phase 4: FIFO + TwoRandom policies ===")
	policiesDemo()

	fmt.Println("\n=== Phase 5: SetMaxSize shrink ===")
	shrinkDemo()

	fmt.Println("\n=== Phase 6: concurrency (10 goroutines, race detector) ===")
	concurrencyDemo()

	fmt.Println("\n=== Phase 7: generic value types ===")
	genericsDemo()
}

func lruDemo() {
	c, err := NewCache[string, int](3)
	must(err)

	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3)
	fmt.Printf("size after 3 puts: %d\n", c.Size())

	if v, err := c.Get("a"); err == nil {
		fmt.Printf("get a=%d (a is now most recent)\n", v)
	}

	c.Put("d", 4) // at capacity: evicts LRU = "b" (a was touched)
	fmt.Printf("after put d: size=%d, snapshot=%v\n", c.Size(), c.Snapshot())

	// update in place at capacity: no eviction
	c.Put("a", 100)
	if v, err := c.Get("a"); err == nil {
		fmt.Printf("a updated in place to %d, size=%d\n", v, c.Size())
	}
}

func errorDemo() {
	c, err := NewCache[string, int](2)
	must(err)

	if _, err := c.Get("missing"); err != nil {
		fmt.Printf("get missing: %v (is ErrKeyNotFound=%v)\n", err, err == ErrKeyNotFound)
	}
	if err := c.Delete("missing"); err != nil {
		fmt.Printf("delete missing: %v\n", err)
	}
	if _, err := NewCache[string, int](0); err != nil {
		fmt.Printf("new cache cap=0: %v\n", err)
	}
}

func ttlDemo() {
	c, err := NewCache[string, int](5, WithTTL[string, int](30*1e6)) // 30ms
	must(err)

	c.Put("temp", 42)
	if v, err := c.Get("temp"); err == nil {
		fmt.Printf("immediate get: %d\n", v)
	}
	sleep(50)
	if _, err := c.Get("temp"); err != nil {
		fmt.Printf("after expiry: %v (is ErrKeyExpired=%v), size=%d\n", err, err == ErrKeyExpired, c.Size())
	}

	// no-TTL entry coexists
	c2, _ := NewCache[string, int](5)
	c2.PutWithTTL("forever", 7, 0)
	sleep(20)
	if v, err := c2.Get("forever"); err == nil {
		fmt.Printf("zero-TTL entry survives: %d\n", v)
	}
}

func policiesDemo() {
	// FIFO: Get does not refresh recency.
	f, _ := NewCache[string, int](3, WithPolicy[string, int](NewFIFOPolicy[string]()))
	f.Put("a", 1)
	f.Put("b", 2)
	f.Get("a") // would save "a" under LRU
	f.Put("c", 3)
	f.Put("d", 4) // FIFO evicts "a" (oldest insert), LRU would evict "b"
	fmt.Printf("FIFO after insert d: %v\n", f.Snapshot())

	// TwoRandom: evicts the staler of 2 sampled keys.
	t, _ := NewCache[string, int](3, WithPolicy[string, int](NewTwoRandomPolicy[string]()))
	t.Put("x", 1)
	t.Put("y", 2)
	t.Get("x")
	sleep(2)
	t.Put("z", 3)
	t.Put("w", 4) // triggers eviction of one of x/y/z
	fmt.Printf("TwoRandom after insert w: size=%d, snapshot=%v\n", t.Size(), t.Snapshot())
}

func shrinkDemo() {
	c, _ := NewCache[string, int](10)
	for i := 0; i < 10; i++ {
		c.Put(fmt.Sprintf("k%d", i), i)
	}
	must(c.SetMaxSize(3))
	fmt.Printf("shrunk 10->3: size=%d, snapshot=%v\n", c.Size(), c.Snapshot())
	c.Put("new", 99) // still respects capacity 3
	fmt.Printf("after put at new capacity: size=%d\n", c.Size())
}

func concurrencyDemo() {
	// capacity > total keys so every Get after Put must hit;
	// capacity invariant still asserted at the end.
	c, _ := NewCache[int, int](2000)
	var wg sync.WaitGroup
	errCh := make(chan error, 10)

	for g := 0; g < 10; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				key := id*100 + i
				c.Put(key, key*2)
				if v, err := c.Get(key); err != nil {
					errCh <- fmt.Errorf("goroutine %d: get %d: %w", id, key, err)
					return
				} else if v != key*2 {
					errCh <- fmt.Errorf("goroutine %d: get %d: wrong value %d", id, key, v)
					return
				}
				if i%3 == 0 {
					_ = c.Delete(key)
				}
			}
		}(g)
	}
	wg.Wait()
	close(errCh)

	errCount := 0
	for err := range errCh {
		fmt.Println("ERROR:", err)
		errCount++
	}
	fmt.Printf("concurrency done: size=%d (must be <= 2000), errors=%d\n", c.Size(), errCount)
	if c.Size() > c.Capacity() {
		fmt.Println("CAPACITY VIOLATION")
	}
}

func genericsDemo() {
	c, _ := NewCache[string, profile](2)
	c.Put("alice", profile{Name: "Alice", Age: 30})
	if v, err := c.Get("alice"); err == nil {
		fmt.Printf("struct value: %+v\n", v)
	}
	keys, _ := NewCache[int, string](2)
	keys.Put(1, "one")
	if v, err := keys.Get(1); err == nil {
		fmt.Printf("int key: %s\n", v)
	}
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func sleep(ms int) {
	time.Sleep(time.Duration(ms) * time.Millisecond)
}
