# Design a Scalable Cache (Problem 19)

Prompt: "Build a scalable cache (end-to-end)." Only this statement was given —
requirements are assumed and stated, not provided.

## Functional Requirements
- The cache should allow clients to store and retrieve values by key (Put/Get).
- The cache should bound memory by a maximum size (number of entries), set at construction.
- When the cache is at capacity, inserting a new key must evict an entry according to the configured eviction policy.
- The cache should support deleting a key explicitly (invalidate).
- The cache should report its current size and capacity.
- The cache should support entry-level TTL: expired entries must not be returned by Get.
- The cache should support changing the max size at runtime (grow is trivial; shrink must evict immediately).
- The cache should be safe for concurrent use by multiple goroutines.
- The cache should be generic: any comparable key type, any value type.


## Phase 1
Clarifications
- Eviction policy: LRU is the default; policy is pluggable via strategy pattern (FIFO, Two-Random as additional policies).
- TTL: lazy expiry (checked on Get) — eager expiry via a min-heap on expiresAt is an extension, not built.
- Get counts as an access for recency (this is what makes it LRU, not FIFO).
- Bounding is by entry count, not bytes — generics can't measure V's size cheaply; Redis bounds bytes because it stores strings. Mention, don't build.
- In-process library, single instance — no persistence, no networking, no distribution (Redis mention only if asked).
- No background janitor goroutine — lazy expiry keeps it simple and correct.
- Zero expiresAt (time.Time zero value) means no TTL for that entry.
- Update to an existing key does NOT evict (it's an overwrite + move-to-front), even at capacity.


## Phase 2
Entities:
- Cache[K, V] — the facade; holds the coordinator mutex and delegates to the policy.
- node[K, V] (unexported) — key, value, expiresAt, prev/next pointers.
- EvictionPolicy [INTERFACE] — OnAccess(key), OnInsert(key), Victim() (key, ok)
  - LRUPolicy — map[K]*node + doubly linked list (dummy head/tail)
  - FIFOPolicy — insert-order queue (singly linked or slice)
  - TwoRandomPolicy — map[K]lastAccess; sample 2 keys, evict the staler
- Sentinel errors: ErrKeyNotFound, ErrKeyExpired, ErrInvalidCapacity.


## Phase 3
Relationships:
- Cache delegates eviction bookkeeping to EvictionPolicy (strategy).
- Cache owns the data map map[K]V; policies track only ORDER, not values.


## Phase 4
Core Data Structures:
- map[K]V (or map[K]*node) for O(1) lookup.
- Doubly linked list with dummy head/tail for O(1) move-to-front and evict-from-tail (LRU).
- One sync.Mutex on Cache (Pattern 2: coordinator lock; every public method locks).
- Sharded locks (hash(key)%N) = stretch goal, described not built.


## Phase 5
Public APIs:
- NewCache[K, V](capacity int, opts ...Option) (*Cache[K, V], error)
- Options: WithTTL(default), WithPolicy(EvictionPolicy)
- Put(key K, value V) — insert or update; evict if at capacity AND key is new
- Get(key K) (V, error) — ErrKeyNotFound / ErrKeyExpired; touch on hit
- Delete(key K) error — explicit invalidate
- Contains(key K) bool — counts as access? NO: non-mutating peek, no touch (state assumption)
- Size() int
- Capacity() int
- SetMaxSize(n int) error — shrink evicts immediately until len <= n
- Snapshot() map[K]V — deep copy for inspection (replaces printMap as public API)


## Phase 6
Execution Flow (Put, new key, at capacity):
- Lock → check key exists? if yes: overwrite value, touch, unlock (no eviction).
- Else: while len >= capacity → Victim() from policy → delete victim from map + policy.
- Insert into map + policy → unlock.

Execution Flow (Get):
- Lock → lookup map → miss: ErrKeyNotFound.
- Hit: check expiresAt < now → expired: Delete, return ErrKeyExpired.
- Touch (policy.OnAccess) → return COPY of value → unlock.


## Phase 7
Key Validations:
- capacity > 0 at construction (ErrInvalidCapacity); SetMaxSize(n) requires n > 0.
- Evict-before-insert ordering: capacity never exceeded, even transiently.
- On shrink: evict loop runs while len > n (multiple evictions in one call).
- Expired entries still occupy capacity until lazily removed — acceptable; Get removes them.


## Phase 8
Test Recipe:
- Happy path: Put/Get round-trip; update in place; size/capacity invariants.
- Eviction: fill to capacity, insert new key → LRU victim gone, new key present.
- LRU order: A B C D inserted, Get(A), insert E → B evicted (not A).
- TTL: expired Get → ErrKeyExpired and entry removed; unexpired hit.
- SetMaxSize shrink: evicts down to new size; grow: no evictions.
- Concurrency: 10 goroutines × mixed Put/Get/Delete; final size <= capacity; go run -race.
- Generics: instantiate with [string, int] and a struct value type.


## Phase 9
Design Decisions:
- D1: Generics (K comparable, V any) over map[string]interface{} — type safety, compile-time key guarantees.
- D2: LRU via map + DLL with dummy head/tail — O(1) get/put/evict, no nil-branching.
- D3: Strategy pattern for eviction policy — LRU default, FIFO/Two-Random pluggable.
- D4: Single coordinator mutex (Pattern 2) — sharding described, not built.
- D5: Lazy TTL expiry — no janitor goroutine, no heap; correctness first.
- D6: Functional options (WithTTL, WithPolicy) — Go has no default parameters.
- D7: Entry-count bounding, not bytes — Redis-style byte accounting out of scope.
- D8: Snapshot() returns copies; no printMap in public API; never leak internal nodes.
