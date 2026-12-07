package main

import (
	"fmt"
	"sync"
)

var once sync.Once

func main() {
	
	counter := &Counter{}
	var wg sync.WaitGroup
	
	for i := 0; i < 100; i++ {
		wg.Add(1);
		go func() {
			for j := 0; j < 1000; j++ {
				counter.Increment()
			}
			wg.Done()
		}()
	}
	
	wg.Wait()
	fmt.Println(counter.GetCount())
	
	cache := &Cache[string, int]{}
	cache.SetKey("foo", 42)
	cache.SetKey("Faizan", 69)
	cache.SetKey("Hello", 2)
	
	for i :=0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cache.GetKey("foo")
		}()
	}
	
	wg.Wait()
	
	config := GetConfig()
	fmt.Println(config)
}

type Counter struct {
	count int
	mu    sync.Mutex
}

func (c *Counter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
}

func (c *Counter) Decrement() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count--
}

func (c *Counter) GetCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

func (c *Counter) Reset() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count = 0
}

type Cache[K comparable, V any] struct {
	mu   sync.RWMutex
	data map[K]V
}

func (c *Cache[K, V]) GetKey(key K) V {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.data[key]
}

func (c *Cache[K, V]) SetKey(key K, value V) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data[key] = value
}

func (c *Cache[K, V]) DeleteKey(key K) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	if _, ok := c.data[key]; ok {
		delete(c.data, key)
	}
}


func (c *Cache[K, V]) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.data)
} 

type Config struct {
	DSN string
	MaxConns int
	Debug bool
}

func GetConfig() *Config {
	var cfg Config
	once.Do(func() {
		cfg = Config{
			DSN:     "user:password@tcp(localhost:3306)/dbname",
			MaxConns: 10,
			Debug:   false,
		}
	})
	return &cfg
}