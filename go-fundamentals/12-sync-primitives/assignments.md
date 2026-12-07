# Assignments — Topic 12: sync Primitives

---

## Assignment 1: Thread-safe Counter with Race Detector

**Spec:**
- Implement a `Counter` struct with `sync.Mutex` and methods:
  - `Increment()`
  - `Decrement()`
  - `Reset()`
  - `Value() int`
- Launch 100 goroutines, each calling `Increment()` 1000 times
- After all goroutines finish, assert `counter.Value() == 100_000`
- Run with `-race` flag to verify no data races: `go run -race ./12-sync-primitives/`

**Skill practiced:** sync.Mutex, WaitGroup, data race detection.

**Hint:** The `-race` flag instruments the binary to detect concurrent accesses. Always test concurrent code with `-race` before shipping. A race is not always visible in output — the program might produce "correct" results but still have undefined behavior.

---

## Assignment 2: Thread-safe Cache with RWMutex

**Spec:**
- Implement `Cache[K comparable, V any]` (generic) with:
  - `Get(key K) (V, bool)` — concurrent-safe read
  - `Set(key K, val V)` — exclusive write
  - `Delete(key K)` — exclusive write
  - `Len() int` — number of entries (read lock)
- Populate the cache, then launch 20 reader goroutines and 5 writer goroutines simultaneously
- Run with `-race` — no races should be detected
- Print the final cache contents after all goroutines finish

**Skill practiced:** sync.RWMutex, concurrent read vs exclusive write, generics with constraints.

**Hint:**
```go
type Cache[K comparable, V any] struct {
    mu    sync.RWMutex
    store map[K]V
}
```

---

## Assignment 3: Singleton via sync.Once

**Spec:**
- Implement a `Config` struct with `DSN string`, `MaxConns int`, `Debug bool`
- Create a global `var once sync.Once` and `var globalConfig *Config`
- Write `GetConfig() *Config` that:
  - On first call: initializes the config (print "loading config..." to prove it runs once)
  - On subsequent calls: returns the cached value
- Call `GetConfig()` from 100 goroutines simultaneously
- Verify "loading config..." appears exactly once

**Skill practiced:** sync.Once, lazy initialization, singleton pattern.

**Hint:**
```go
func GetConfig() *Config {
    once.Do(func() {
        fmt.Println("loading config...")
        globalConfig = &Config{DSN: "postgres://...", MaxConns: 10, Debug: true}
    })
    return globalConfig
}
```
`once.Do` guarantees the function runs exactly once even with concurrent callers. All callers block until the initialization is complete.
