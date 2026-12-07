package main

// FIFO: evicts in insertion order; Get does not touch.
// Callers must hold the coordinator lock (c.mu).

type fifoEntry[K comparable] struct {
	key  K
	prev *fifoEntry[K]
	next *fifoEntry[K]
}

type fifoPolicy[K comparable] struct {
	items map[K]*fifoEntry[K]
	head  *fifoEntry[K] // dummy
	tail  *fifoEntry[K] // dummy
}

func NewFIFOPolicy[K comparable]() *fifoPolicy[K] {
	h := &fifoEntry[K]{}
	t := &fifoEntry[K]{}
	h.next = t
	t.prev = h
	return &fifoPolicy[K]{items: make(map[K]*fifoEntry[K]), head: h, tail: t}
}

func (f *fifoPolicy[K]) OnInsert(key K) {
	e := &fifoEntry[K]{key: key}
	f.items[key] = e
	e.prev = f.tail.prev
	e.next = f.tail
	f.tail.prev.next = e
	f.tail.prev = e
}

func (f *fifoPolicy[K]) OnAccess(key K) {} // FIFO: reads don't matter

func (f *fifoPolicy[K]) OnRemove(key K) {
	if e, ok := f.items[key]; ok {
		f.unlink(e)
		delete(f.items, key)
	}
}

func (f *fifoPolicy[K]) Victim() (K, bool) {
	first := f.head.next
	if first == f.tail {
		var zero K
		return zero, false
	}
	f.unlink(first)
	delete(f.items, first.key)
	return first.key, true
}

func (f *fifoPolicy[K]) unlink(e *fifoEntry[K]) {
	delete(f.items, e.key)
	e.prev.next = e.next
	e.next.prev = e.prev
}
