package main

import "time"

// Two-Random: on eviction, sample 2 keys, evict the one last accessed earlier.
// Approximates LRU hit rate with O(1) bookkeeping and no list maintenance.
// Callers must hold the coordinator lock (c.mu).

type twoRandomPolicy[K comparable] struct {
	lastAccess map[K]time.Time
}

func NewTwoRandomPolicy[K comparable]() *twoRandomPolicy[K] {
	return &twoRandomPolicy[K]{lastAccess: make(map[K]time.Time)}
}

func (t *twoRandomPolicy[K]) OnInsert(key K) { t.lastAccess[key] = time.Now() }
func (t *twoRandomPolicy[K]) OnAccess(key K) { t.lastAccess[key] = time.Now() }

func (t *twoRandomPolicy[K]) OnRemove(key K) { delete(t.lastAccess, key) }

func (t *twoRandomPolicy[K]) Victim() (K, bool) {
	if len(t.lastAccess) == 0 {
		var zero K
		return zero, false
	}
	// Sample up to 2 keys via map iteration (random start).
	var candidates []K
	for k := range t.lastAccess {
		candidates = append(candidates, k)
		if len(candidates) == 2 {
			break
		}
	}
	victim := candidates[0]
	if len(candidates) == 2 && t.lastAccess[candidates[1]].Before(t.lastAccess[candidates[0]]) {
		victim = candidates[1]
	}
	delete(t.lastAccess, victim)
	return victim, true
}
