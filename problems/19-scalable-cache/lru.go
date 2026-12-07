package main

// LRU: map + doubly linked list with dummy head/tail.
// Front = most recently used, tail = least recently used.
// Callers must hold the coordinator lock (c.mu).

type node[K comparable] struct {
	key  K
	prev *node[K]
	next *node[K]
}

type lruPolicy[K comparable] struct {
	items map[K]*node[K]
	head  *node[K] // dummy
	tail  *node[K] // dummy
}

func NewLRUPolicy[K comparable]() *lruPolicy[K] {
	h := &node[K]{}
	t := &node[K]{}
	h.next = t
	t.prev = h
	return &lruPolicy[K]{items: make(map[K]*node[K]), head: h, tail: t}
}

func (l *lruPolicy[K]) OnInsert(key K) { l.pushFront(&node[K]{key: key}) }

func (l *lruPolicy[K]) OnAccess(key K) {
	if n, ok := l.items[key]; ok {
		l.remove(n)
		l.pushFront(n)
	}
}

func (l *lruPolicy[K]) OnRemove(key K) {
	if n, ok := l.items[key]; ok {
		l.remove(n)
		delete(l.items, key)
	}
}

func (l *lruPolicy[K]) Victim() (K, bool) {
	last := l.tail.prev
	if last == l.head {
		var zero K
		return zero, false
	}
	l.remove(last)
	delete(l.items, last.key)
	return last.key, true
}

func (l *lruPolicy[K]) pushFront(n *node[K]) {
	l.items[n.key] = n
	n.prev = l.head
	n.next = l.head.next
	l.head.next.prev = n
	l.head.next = n
}

func (l *lruPolicy[K]) remove(n *node[K]) {
	delete(l.items, n.key)
	n.prev.next = n.next
	n.next.prev = n.prev
}
