# Problem 1: Thread-Safe In-Memory Rate Limiter

**Difficulty:** ⭐⭐ (warmup)
**Estimated time:** 60–90 min

---

## Context

You're building a rate limiter library that API gateways, background workers, or RPC clients can embed. It must be in-process (no Redis), safe for concurrent use, and support multiple algorithms.

---

## Functional Requirements

1. **Core API:**
   ```go
   Allow(key string) bool                      // non-blocking, returns true if request is permitted
   AllowN(key string, n int) bool              // same, consumes n tokens at once
   Wait(ctx context.Context, key string) error // blocks until a token is available or ctx is done
   ```
2. **Per-key limits.** Different users/IPs have independent buckets. The same limiter instance serves many keys.
3. **Pluggable algorithm.** Support **at least two**:
   - **Token Bucket** — capacity + refill rate (tokens per second).
   - **Fixed Window Counter** — N requests per window W.
   - *(Stretch: Sliding Window Log, Leaky Bucket.)*
4. **Configuration per limiter:** capacity, refill rate (or window size + limit), passed at construction.
5. **Observability:** expose `Stats(key string) Stats` returning `{Allowed, Denied, CurrentTokens}` or equivalent.

## Non-Functional Requirements

- **Thread-safe.** Thousands of goroutines calling `Allow` on the same or different keys concurrently.
- **Low contention.** A hot key should not block unrelated keys. *(Hint: per-key lock, or sharded map.)*
- **No goroutine leaks.** No background refill goroutine per key (wasteful). Use **lazy refill** — compute tokens on demand based on `time.Now()`.
- **Memory bounded.** If a key hasn't been used in a long time, it should be evictable. *(Stretch: add TTL-based cleanup.)*

## Concurrency Expectations

- Add concurrency where it matters: **the map of key → bucket is shared state**. Options:
  - `sync.RWMutex` around a plain `map[string]*bucket`
  - `sync.Map` (measure first — often slower for this access pattern)
  - Sharded map (N mutexes, key hash picks shard) — best for high contention
- Each per-key bucket needs its **own** mutex so updates to one key don't block another.
- **Must pass `go test -race` with 100+ concurrent goroutines.**

## Suggested Interfaces

```go
// Algorithm is the pluggable rate-limit strategy.
type Algorithm interface {
    // Allow attempts to consume n tokens at time `now`. Returns true if allowed.
    Allow(now time.Time, n int) bool
    // NextAvailable returns when the next token will be available.
    NextAvailable(now time.Time) time.Time
}

// Limiter is the public API.
type Limiter interface {
    Allow(key string) bool
    AllowN(key string, n int) bool
    Wait(ctx context.Context, key string) error
    Stats(key string) Stats
}
```

Then:
```go
func NewTokenBucket(capacity int, refillPerSec float64) Algorithm
func NewFixedWindow(limit int, window time.Duration) Algorithm
func NewLimiter(factory func() Algorithm) Limiter  // factory creates a new Algorithm per key
```

## Edge Cases (expect me to probe these)

1. Clock jumps backward (NTP adjustment). What happens?
2. A key is accessed for the first time — does it start full or empty?
3. `AllowN(key, n)` where `n > capacity` — should return `false` immediately, not block forever in `Wait`.
4. `Wait` with an already-cancelled context — must return immediately with `ctx.Err()`.
5. Two goroutines call `Allow` at the exact same nanosecond. Does exactly one get the last token?
6. Very high QPS on a single key — is there lock contention? Show you measured it or reasoned about it.
7. Keys accumulating forever — memory leak. How would you evict?

## Deliverables

```
solution/
├── go.mod
├── limiter.go          // public API + key→bucket management
├── token_bucket.go     // Algorithm impl
├── fixed_window.go     // Algorithm impl
├── limiter_test.go     // unit + concurrent tests with -race
└── README.md           // your design notes, tradeoffs, what you'd do differently at scale
```

## Best Practices to Apply

- Lazy refill, not a background goroutine.
- `time.Now()` once per call, pass it down — makes testing with a fake clock trivial.
- Inject a `Clock` interface (`Now() time.Time`) so tests don't depend on wall time.
- Pointer receivers on the Algorithm implementations (they mutate).
- Return copies from `Stats`, not the internal struct.

## Anti-Patterns to Avoid

- ❌ One goroutine per key refilling tokens on a ticker (doesn't scale, leaks on eviction).
- ❌ Global `var limiter = ...` (untestable).
- ❌ `time.Sleep` inside `Wait` — use `time.NewTimer` + `select { case <-ctx.Done(): case <-timer.C: }`.
- ❌ Holding the map lock while calling into the bucket. Grab the bucket pointer under the map lock, release it, then lock the bucket.
- ❌ `panic` on invalid config — return error from constructor.

## Stretch Goals

- Sharded map (16 shards) and benchmark contention vs single RWMutex.
- Sliding window log algorithm.
- TTL eviction of idle keys via a background janitor goroutine (with clean shutdown).
- `Close()` method that stops the janitor and releases resources.

## Self-Review Checklist (before submitting to me)

- [ ] `go test -race ./...` passes
- [ ] `go vet ./...` clean
- [ ] At least one test spawns 100+ goroutines hammering the same key
- [ ] At least one test uses a fake clock to verify refill math exactly
- [ ] `Wait` honors context cancellation
- [ ] No goroutine leaks (use `goleak` or manual check)
- [ ] Design notes in `README.md` explain your algorithm choice and concurrency strategy
