package main

import (
	"sync"
	"time"
)

type entry[V any] struct {
	value     V
	expiresAt time.Time // zero = no expiry
}

func (e *entry[V]) expired(now time.Time) bool {
	return !e.expiresAt.IsZero() && e.expiresAt.Before(now)
}

// Cache is a bounded, thread-safe, generic in-memory cache.
type Cache[K comparable, V any] struct {
	mu         sync.Mutex
	capacity   int
	items      map[K]*entry[V]
	policy     EvictionPolicy[K]
	defaultTTL time.Duration
}

// Option configures a Cache at construction (Go has no default parameters).
type Option[K comparable, V any] func(*Cache[K, V])

// WithTTL sets a default TTL applied to entries inserted without one.
func WithTTL[K comparable, V any](d time.Duration) Option[K, V] {
	return func(c *Cache[K, V]) { c.defaultTTL = d }
}

// WithPolicy overrides the eviction policy (default: LRU).
func WithPolicy[K comparable, V any](p EvictionPolicy[K]) Option[K, V] {
	return func(c *Cache[K, V]) { c.policy = p }
}

func NewCache[K comparable, V any](capacity int, opts ...Option[K, V]) (*Cache[K, V], error) {
	if capacity <= 0 {
		return nil, ErrInvalidCapacity
	}
	c := &Cache[K, V]{
		capacity: capacity,
		items:    make(map[K]*entry[V], capacity),
		policy:   NewLRUPolicy[K](),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

// Put inserts or updates key. Updating an existing key never evicts.
func (c *Cache[K, V]) Put(key K, value V) {
	c.PutWithTTL(key, value, 0)
}

// PutWithTTL inserts/updates with an explicit TTL (0 = default TTL if set, else no expiry).
func (c *Cache[K, V]) PutWithTTL(key K, value V, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if e, ok := c.items[key]; ok {
		e.value = value
		e.expiresAt = c.expiryFrom(ttl)
		c.policy.OnAccess(key)
		return
	}

	for len(c.items) >= c.capacity {
		victim, ok := c.policy.Victim()
		if !ok {
			break
		}
		delete(c.items, victim)
	}

	e := &entry[V]{value: value, expiresAt: c.expiryFrom(ttl)}
	c.items[key] = e
	c.policy.OnInsert(key)
}

// Get returns a copy of the value; hits touch recency, expired hits delete the entry.
func (c *Cache[K, V]) Get(key K) (V, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.items[key]
	if !ok {
		var zero V
		return zero, ErrKeyNotFound
	}
	if e.expired(time.Now()) {
		c.removeLocked(key)
		var zero V
		return zero, ErrKeyExpired
	}
	c.policy.OnAccess(key)
	return e.value, nil
}

// Delete removes a key explicitly.
func (c *Cache[K, V]) Delete(key K) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.items[key]; !ok {
		return ErrKeyNotFound
	}
	c.removeLocked(key)
	return nil
}

// Contains is a non-touching peek (expired entries report false).
func (c *Cache[K, V]) Contains(key K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.items[key]
	return ok && !e.expired(time.Now())
}

// Size returns the number of live entries (expired-but-undeleted still counted).
func (c *Cache[K, V]) Size() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items)
}

// Capacity returns the current max size.
func (c *Cache[K, V]) Capacity() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.capacity
}

// SetMaxSize resizes the cache; shrinking evicts immediately until len <= n.
func (c *Cache[K, V]) SetMaxSize(n int) error {
	if n <= 0 {
		return ErrInvalidCapacity
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	c.capacity = n
	for len(c.items) > n {
		victim, ok := c.policy.Victim()
		if !ok {
			break
		}
		delete(c.items, victim)
	}
	return nil
}

// Snapshot returns a copy of all live (non-expired) entries.
func (c *Cache[K, V]) Snapshot() map[K]V {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	out := make(map[K]V, len(c.items))
	for k, e := range c.items {
		if !e.expired(now) {
			out[k] = e.value
		}
	}
	return out
}

// removeLocked deletes key from map and policy. Callers must hold c.mu.
func (c *Cache[K, V]) removeLocked(key K) {
	delete(c.items, key)
	c.policy.OnRemove(key)
}

// expiryFrom resolves an explicit ttl against the default TTL. 0 = no expiry
// unless a default was configured.
func (c *Cache[K, V]) expiryFrom(ttl time.Duration) time.Time {
	d := ttl
	if d == 0 {
		d = c.defaultTTL
	}
	if d == 0 {
		return time.Time{}
	}
	return time.Now().Add(d)
}
