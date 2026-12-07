# Problem 2: Thread-Safe LRU Cache with TTL

**Difficulty:** ⭐⭐⭐
**Estimated time:** 90–120 min

---

## Context

You're building a general-purpose in-memory cache for a backend service. Think: caching user profiles, config values, DB query results. It must be bounded (LRU eviction), support per-entry TTL, and be safe under heavy concurrent access.

---

## Functional Requirements

1. **Core API (generic — use Go 1.18+ type parameters):**
   ```go
   type Cache[K comparable, V any] interface {
       Get(key K) (V, bool)
       Set(key K, value V)
       SetWithTTL(key K, value V, ttl time.Duration)
       Delete(key K)
       Len() int
       Close()
   }
   ```
2. **LRU eviction.** Fixed capacity N. When full, evict the least-recently-used entry on `Set`.
3. **TTL.** Per-entry expiration. Default TTL at cache level, overridable per `SetWithTTL`. TTL=0 means no expiration.
4. **Lazy + active expiration.**
   - Lazy: `Get` on an expired key returns `(zero, false)` and removes it.
   - Active: a background janitor periodically sweeps and removes expired entries.
5. **Stats:** `Stats() { Hits, Misses, Evictions, Expirations }`.
6. **Optional callback on eviction:** `OnEvict func(key K, value V, reason Reason)` where `Reason ∈ {Evicted, Expired, Deleted}`.

## Non-Functional Requirements

- **O(1) `Get` and `Set`** (amortized). Use doubly-linked list + map — the classic.
- **Concurrent-safe.** Many readers, fewer writers — `sync.RWMutex` is the natural fit. *But LRU's `Get` mutates the list (moves to front) — so read-lock isn't enough for `Get`. Think about this.*
- **No goroutine leaks.** Janitor must stop cleanly on `Close()`.
- **`Close()` is idempotent.** Calling twice doesn't panic.

## Concurrency Expectations

- **`Get` requires a write lock** because it moves the node to the front of the LRU list. *(Advanced: you can use a separate "recent access" log processed asynchronously so `Get` only needs a read lock. That's a stretch goal — don't do it first pass.)*
- Janitor goroutine runs on a `time.Ticker`. Must:
  - Stop when `Close()` is called.
  - Not hold the cache lock while iterating the entire map (use a snapshot or chunked sweep to avoid long pauses).
- Support graceful shutdown: after `Close()`, further calls to `Get/Set` should be safe no-ops (or return an error — your call, document it).

## Suggested Design

```
┌───────────────────────────────────────────┐
│  map[K]*entry                             │
│                                           │
│  head ⇄ entry ⇄ entry ⇄ entry ⇄ tail     │
│         (MRU)              (LRU)          │
└───────────────────────────────────────────┘

type entry[K, V] struct {
    key       K
    value     V
    expiresAt time.Time  // zero = never
    prev, next *entry[K, V]
}
```

## Edge Cases

1. `Set` an existing key — update value, **move to front**, update TTL.
2. Capacity of 1 — every `Set` evicts the previous.
3. Capacity of 0 — reject in constructor? Or no-op cache? Document.
4. TTL of 0 passed to `SetWithTTL` — never expires, or uses default? Document.
5. Janitor running while `Close()` is called — must not panic or leak.
6. Eviction callback panics — must not break the cache. Recover and log, or document that it must not panic.
7. Concurrent `Set` and `Get` on the same key — no race.

## Deliverables

```
solution/
├── go.mod
├── cache.go            // public API, generics
├── lru.go              // doubly-linked list internals
├── janitor.go          // active expiration
├── cache_test.go       // unit tests
├── cache_race_test.go  // concurrent tests, run with -race
├── bench_test.go       // benchmarks: Get hit, Get miss, Set (with and without eviction)
└── README.md           // design notes
```

## Best Practices to Apply

- **Generics** with `K comparable, V any`. Don't use `interface{}` — you lose type safety.
- Embed a `sync.Mutex` (unexported) in the cache struct.
- `defer mu.Unlock()` after every `Lock()`.
- Janitor uses `time.NewTicker` + `select` on `ticker.C` and `stopCh`. Never `time.Sleep`.
- `Close()` uses `sync.Once` to prevent double-close panics.
- Eviction callback invoked **after** releasing the lock (never hold a lock while calling user code).

## Anti-Patterns to Avoid

- ❌ Using `container/list` — it's `interface{}`-based and allocates more. Roll your own typed list for this exercise (good learning; in prod you'd measure).
- ❌ Holding the mutex while calling `OnEvict`. Deadlock risk if the user's callback re-enters the cache.
- ❌ Janitor that iterates the full map under a write lock for seconds at a time — blocks all readers.
- ❌ `defer` inside the janitor's for-loop (accumulates).
- ❌ Closing `stopCh` twice (panics). Use `sync.Once`.
- ❌ Returning pointers to internal entry data (caller mutates your cache). Return value copies.

## Stretch Goals

- **Sharded cache** — N shards, each with its own lock + LRU. Pick shard by `hash(key) % N`. Benchmark vs single-lock.
- **Lock-free `Get`** using a separate ring buffer of recent accesses, processed by a single writer goroutine. (This is how Ristretto works — study after you finish the basic version.)
- **Size-bytes eviction** instead of count-based — each `Set` takes a `cost int` parameter.
- **`GetOrLoad(key, loader func() V)`** — single-flight pattern using `golang.org/x/sync/singleflight` or a manual impl. Prevents thundering herd on cache miss.

## Self-Review Checklist

- [ ] `go test -race ./...` passes with concurrent tests spawning 100+ goroutines
- [ ] LRU ordering is correct after mixed `Get`/`Set` sequences (table-driven test)
- [ ] TTL expiration tested with a fake clock (inject `Clock` interface)
- [ ] `Close()` stops the janitor — verify with `runtime.NumGoroutine()` before/after
- [ ] `Close()` is idempotent (call it twice in a test, expect no panic)
- [ ] Benchmarks recorded in `README.md`
- [ ] No `container/list` (you wrote your own typed DLL)
- [ ] `go vet` clean; `staticcheck` clean if installed
