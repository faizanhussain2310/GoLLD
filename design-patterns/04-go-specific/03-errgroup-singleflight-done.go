// =============================================================================
// GO-SPECIFIC PATTERN 4: ERRGROUP
// GO-SPECIFIC PATTERN 5: SINGLEFLIGHT
// GO-SPECIFIC PATTERN 6: DONE CHANNEL / CONTEXT PROPAGATION
// =============================================================================
//
// ERRGROUP:
//   Run N goroutines concurrently. If any fails, cancel the rest and return
//   the first error. golang.org/x/sync/errgroup.
//
// SINGLEFLIGHT:
//   If N goroutines call the same expensive function with the same key
//   simultaneously, only ONE call is made. All callers share the result.
//   Prevents thundering herd / cache stampede.
//
// DONE CHANNEL:
//   Use a channel (or context) to signal all goroutines to stop.
//   The foundation of graceful shutdown in Go.
//
// =============================================================================

package gospecific

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// =============================================================================
// ERRGROUP (manual implementation — shows the concept)
// In real code: use golang.org/x/sync/errgroup
// =============================================================================

// ErrGroup runs goroutines, collects first error, cancels context on first error.
type ErrGroup struct {
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	once     sync.Once
	firstErr error
}

func NewErrGroup(ctx context.Context) (*ErrGroup, context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	return &ErrGroup{cancel: cancel}, ctx
}

// Go starts a goroutine. If fn returns non-nil error, the group cancels.
func (g *ErrGroup) Go(fn func() error) {
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		if err := fn(); err != nil {
			g.once.Do(func() { // only record the FIRST error
				g.firstErr = err
				g.cancel() // cancel ctx → other goroutines should exit
			})
		}
	}()
}

// Wait blocks until all goroutines finish. Returns first error (or nil).
func (g *ErrGroup) Wait() error {
	g.wg.Wait()
	g.cancel() // clean up ctx resources even if no error
	return g.firstErr
}

// ─────────────────────────────────────────────────────────────────────────────
// ERRGROUP DEMO: fetch multiple URLs concurrently, fail fast
// ─────────────────────────────────────────────────────────────────────────────

type FetchResult struct {
	URL  string
	Body string
}

// FetchAll fetches all URLs in parallel. Returns on first error.
func FetchAll(ctx context.Context, urls []string) ([]FetchResult, error) {
	g, gCtx := NewErrGroup(ctx)
	results := make([]FetchResult, len(urls))

	for i, url := range urls {
		i, url := i, url // capture for goroutine
		g.Go(func() error {
			// Simulate HTTP fetch
			select {
			case <-gCtx.Done():
				return gCtx.Err() // cancelled — stop work
			case <-time.After(10 * time.Millisecond): // simulated latency
			}

			if url == "http://fail.example.com" {
				return fmt.Errorf("failed to fetch %s: connection refused", url)
			}

			results[i] = FetchResult{URL: url, Body: "response from " + url}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}
	return results, nil
}

// =============================================================================
// SINGLEFLIGHT (manual implementation — shows the concept)
// In real code: use golang.org/x/sync/singleflight
// =============================================================================

type call struct {
	wg  sync.WaitGroup
	val interface{}
	err error
}

// SingleFlight deduplicates concurrent calls with the same key.
type SingleFlight struct {
	mu sync.Mutex
	m  map[string]*call
}

// Do executes fn for key. If a call with the same key is in flight,
// the second caller blocks until the first completes and returns its result.
func (sf *SingleFlight) Do(key string, fn func() (interface{}, error)) (interface{}, error) {
	sf.mu.Lock()
	if sf.m == nil {
		sf.m = make(map[string]*call)
	}

	if c, ok := sf.m[key]; ok {
		// Already in flight — wait for it to complete
		sf.mu.Unlock()
		c.wg.Wait()
		return c.val, c.err
	}

	// First caller — make the call
	c := &call{}
	c.wg.Add(1)
	sf.m[key] = c
	sf.mu.Unlock()

	c.val, c.err = fn()
	c.wg.Done()

	sf.mu.Lock()
	delete(sf.m, key) // remove so next call can fly again
	sf.mu.Unlock()

	return c.val, c.err
}

// ─────────────────────────────────────────────────────────────────────────────
// SINGLEFLIGHT DEMO: cache miss thundering herd prevention
// ─────────────────────────────────────────────────────────────────────────────

type CacheWithSF struct {
	mu      sync.RWMutex
	cache   map[string]string
	sf      SingleFlight
	dbCalls int // track how many DB calls were actually made
}

func NewCacheWithSF() *CacheWithSF {
	return &CacheWithSF{cache: make(map[string]string)}
}

func (c *CacheWithSF) Get(key string) (string, error) {
	// Fast path: cache hit
	c.mu.RLock()
	if val, ok := c.cache[key]; ok {
		c.mu.RUnlock()
		return val, nil
	}
	c.mu.RUnlock()

	// Slow path: cache miss — use singleflight to prevent stampede
	val, err := c.sf.Do(key, func() (interface{}, error) {
		// Only ONE goroutine reaches here for each key, even if 1000 called Get concurrently
		time.Sleep(20 * time.Millisecond) // simulate DB query

		c.mu.Lock()
		c.dbCalls++ // counted once per key, not once per goroutine
		c.mu.Unlock()

		result := "value-for-" + key

		c.mu.Lock()
		c.cache[key] = result
		c.mu.Unlock()

		return result, nil
	})
	if err != nil {
		return "", err
	}
	return val.(string), nil
}

// =============================================================================
// DONE CHANNEL + GRACEFUL SHUTDOWN
// =============================================================================

// Service has a background goroutine. Done channel is the shutdown signal.
type BackgroundService struct {
	done chan struct{}
	wg   sync.WaitGroup
}

func NewBackgroundService() *BackgroundService {
	return &BackgroundService{done: make(chan struct{})}
}

func (s *BackgroundService) Start() {
	s.wg.Add(1)
	go s.ticker()

	s.wg.Add(1)
	go s.heartbeat()
}

func (s *BackgroundService) ticker() {
	defer s.wg.Done()
	t := time.NewTicker(100 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-s.done: // shutdown signal
			fmt.Println("ticker: shutting down")
			return
		case tick := <-t.C:
			fmt.Printf("ticker: tick at %v\n", tick.Format("15:04:05.000"))
		}
	}
}

func (s *BackgroundService) heartbeat() {
	defer s.wg.Done()
	for {
		select {
		case <-s.done:
			fmt.Println("heartbeat: shutting down")
			return
		case <-time.After(250 * time.Millisecond):
			fmt.Println("heartbeat: alive")
		}
	}
}

// Stop signals all goroutines to exit and waits for them.
func (s *BackgroundService) Stop() {
	close(s.done) // broadcast to ALL goroutines — closing a channel is a broadcast
	s.wg.Wait()
	fmt.Println("service stopped cleanly")
}

// ─────────────────────────────────────────────────────────────────────────────
// Context-based shutdown (modern pattern — prefer over raw done channel)
// ─────────────────────────────────────────────────────────────────────────────

type ContextService struct {
	wg sync.WaitGroup
}

func (s *ContextService) Start(ctx context.Context) {
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		for {
			select {
			case <-ctx.Done(): // works with both cancel AND deadline/timeout
				fmt.Println("worker: context cancelled:", ctx.Err())
				return
			case <-time.After(50 * time.Millisecond):
				fmt.Println("worker: doing work")
			}
		}
	}()
}

func (s *ContextService) Wait() { s.wg.Wait() }

// =============================================================================
// DEMO
// =============================================================================

func ConcurrencyPatternsDemo() {
	fmt.Println("=== ErrGroup ===")
	ctx := context.Background()

	// All succeed
	results, err := FetchAll(ctx, []string{
		"http://a.example.com",
		"http://b.example.com",
		"http://c.example.com",
	})
	if err != nil {
		fmt.Println("error:", err)
	} else {
		for _, r := range results {
			fmt.Println("fetched:", r.URL)
		}
	}

	// One fails — rest cancelled
	_, err = FetchAll(ctx, []string{
		"http://a.example.com",
		"http://fail.example.com",
		"http://c.example.com",
	})
	fmt.Println("expected error:", err)

	fmt.Println("\n=== SingleFlight ===")
	cache := NewCacheWithSF()
	var wg sync.WaitGroup

	// 50 goroutines all try to get the same key simultaneously
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			val, _ := cache.Get("user:42")
			_ = val
		}()
	}
	wg.Wait()

	cache.mu.RLock()
	fmt.Printf("50 callers, but only %d DB call(s) made\n", cache.dbCalls)
	cache.mu.RUnlock()

	fmt.Println("\n=== Done Channel Shutdown ===")
	svc := NewBackgroundService()
	svc.Start()
	time.Sleep(350 * time.Millisecond)
	svc.Stop()

	fmt.Println("\n=== Context Shutdown ===")
	ctx2, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	csvc := &ContextService{}
	csvc.Start(ctx2)
	csvc.Wait()
}

// =============================================================================
// TRADEOFFS
// =============================================================================
//
// ERRGROUP:
//   ✅ Fail-fast: first error cancels all parallel work.
//   ✅ Clean: one Wait() call, one error to handle.
//   ✅ Structured concurrency — you can't forget to Wait.
//   ❌ First error wins — subsequent errors are lost. If you need ALL errors,
//      collect them in a slice with a mutex.
//   ❌ Not appropriate when you want some successes despite some failures.
//      Use a results channel pattern instead.
//   USE WHEN: "all must succeed" parallel operations (fetch 10 dependencies,
//             run 3 sub-queries, validate multiple fields in parallel).
//
// SINGLEFLIGHT:
//   ✅ Prevents thundering herd on cache miss — reduces DB/API load dramatically.
//   ✅ First caller absorbs cost, others wait — no duplicate work.
//   ❌ All concurrent callers share the result — if the first call fails,
//      they all get that error. If you want retry-per-caller, don't use this.
//   ❌ Only deduplicates CONCURRENT calls. If calls are sequential, no effect.
//   ❌ Long-running fn holds up all callers — ensure fn has a timeout.
//   USE WHEN: expensive reads that many goroutines might request simultaneously
//             (user profile, config, authentication token refresh).
//
// DONE CHANNEL vs CONTEXT:
//   Done channel:
//     ✅ Simple, zero dependencies
//     ❌ Can't carry deadline or values
//     ❌ Must create separately — not composable
//   Context:
//     ✅ Carries cancellation, deadline, AND values in one type
//     ✅ Composable via WithCancel/WithTimeout/WithDeadline
//     ✅ Standard across the stdlib — any library that accepts ctx will respect cancellation
//     ❌ Slightly more boilerplate (context.WithCancel → defer cancel())
//   RULE: always use Context in new code. Done channel is for when you own
//         the goroutine lifecycle and don't need ctx.Value or deadlines.
//
// REAL-WORLD GO:
//   ERRGROUP:   golang.org/x/sync/errgroup (used everywhere — kubectl, Prometheus, etc.)
//   SINGLEFLIGHT: golang.org/x/sync/singleflight (used in groupcache, fastcache)
//   DONE/CONTEXT: http.Request.Context, database/sql queries, gRPC calls — all of stdlib
// =============================================================================
