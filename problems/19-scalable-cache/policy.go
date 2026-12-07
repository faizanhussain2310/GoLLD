package main

// EvictionPolicy tracks access/insertion order and selects eviction victims.
// Implementations must be goroutine-safe by convention: the Cache coordinator
// lock guards all policy calls (callers must hold c.mu).
type EvictionPolicy[K comparable] interface {
	// OnInsert records a newly inserted key.
	OnInsert(key K)
	// OnAccess records a key being read or written (LRU touch).
	OnAccess(key K)
	// OnRemove forgets a key (explicit delete or eviction).
	OnRemove(key K)
	// Victim returns the key to evict. ok=false if empty.
	Victim() (key K, ok bool)
}
