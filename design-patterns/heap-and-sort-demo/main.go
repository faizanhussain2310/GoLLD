package main

import (
	"container/heap"
	"fmt"
	"sort"
)

// ============================================================
// 1. HEAP — the order book data structure
// ============================================================

// OrderEntry is one resting limit order on the book.
type OrderEntry struct {
	orderId   int64
	accountId int64
	price     int64
	quantity  int64
	createdAt int64 // sequence number for FIFO tie-breaking

	heapIndex int // back-pointer: where this element sits in the slice
}

// --- AskHeap: min-heap (lowest ask on top). Implements heap.Interface. ---

type AskHeap []*OrderEntry

func (h AskHeap) Len() int { return len(h) }

// Less defines priority: lower price first; same price -> earlier order first (FIFO).
func (h AskHeap) Less(i, j int) bool {
	if h[i].price != h[j].price {
		return h[i].price < h[j].price
	}
	return h[i].createdAt < h[j].createdAt
}

// Swap must maintain the heapIndex back-pointers.
func (h AskHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].heapIndex = i
	h[j].heapIndex = j
}

func (h *AskHeap) Push(x any) {
	e := x.(*OrderEntry)
	e.heapIndex = len(*h)
	*h = append(*h, e)
}

func (h *AskHeap) Pop() any {
	old := *h
	n := len(old)
	e := old[n-1]
	old[n-1] = nil // avoid memory leak
	e.heapIndex = -1
	*h = old[:n-1]
	return e
}

// --- BidHeap: max-heap (highest bid on top). Only Less differs. ---

type BidHeap []*OrderEntry

func (h BidHeap) Len() int { return len(h) }
func (h BidHeap) Less(i, j int) bool {
	if h[i].price != h[j].price {
		return h[i].price > h[j].price // higher price first
	}
	return h[i].createdAt < h[j].createdAt
}
func (h BidHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].heapIndex = i
	h[j].heapIndex = j
}
func (h *BidHeap) Push(x any) {
	e := x.(*OrderEntry)
	e.heapIndex = len(*h)
	*h = append(*h, e)
}
func (h *BidHeap) Pop() any {
	old := *h
	n := len(old)
	e := old[n-1]
	old[n-1] = nil
	e.heapIndex = -1
	*h = old[:n-1]
	return e
}

// ============================================================
// 2. DEMO: heapify, push, peek, pop, partial fill, cancel
// ============================================================

func demoHeap() {
	fmt.Println("========== HEAP DEMO (order book) ==========")

	// --- Build: heapify an existing slice in O(n) ---
	// Sellers arrive in RANDOM price order — the heap reorganizes them.
	asks := &AskHeap{
		{orderId: 1, price: 102, quantity: 10, createdAt: 1},
		{orderId: 2, price: 98, quantity: 5, createdAt: 2},
		{orderId: 3, price: 100, quantity: 8, createdAt: 3},
	}
	heap.Init(asks) // HEAPIFY: turns any slice into a valid heap in O(n)
	fmt.Println("After heapify, top of ask book (peek):", describe((*asks)[0]))
	// -> order 2 @ 98 (cheapest ask floats to the top automatically)

	// --- PEEK: look at the best order WITHOUT removing it (zero cost) ---
	best := (*asks)[0]
	fmt.Println("Peek again (still there):", describe(best))

	// --- PUSH: add a new resting order, O(log n) ---
	heap.Push(asks, &OrderEntry{orderId: 4, price: 99, quantity: 3, createdAt: 4})
	fmt.Println("Pushed SELL 3 @ 99. New top:", describe((*asks)[0])) // still order 2 @ 98

	// --- FIFO tie-break: same price -> earlier createdAt wins ---
	heap.Push(asks, &OrderEntry{orderId: 5, price: 98, quantity: 2, createdAt: 5})
	fmt.Println("Pushed SELL 2 @ 98 (same price, later). Top is still:", describe((*asks)[0]))

	// --- POP: remove and return the best order, O(log n) ---
	popped := heap.Pop(asks).(*OrderEntry)
	fmt.Println("Popped best:", describe(popped)) // order 2 @ 98 (earlier createdAt)
	fmt.Println("New top after pop:", describe((*asks)[0]))

	// --- PARTIAL FILL: consume some qty; order STAYS in the heap ---
	maker := (*asks)[0] // the new best
	fmt.Println("Partial fill: buyer takes", min(2, maker.quantity), "of", describe(maker))
	maker.quantity -= 2 // partially filled — still the cheapest, stays on top
	fmt.Println("Maker after partial fill:", describe(maker))
	// NOTE: no heap.Fix needed — price and createdAt (the ordering keys) didn't change.
	// quantity is NOT part of Less(), so the heap stays valid.

	// --- CANCEL: remove an arbitrary order by its heapIndex, O(log n) ---
	victim := (*asks)[0] // suppose this order gets cancelled
	fmt.Println("Cancelling:", describe(victim))
	heap.Remove(asks, victim.heapIndex) // this is why heapIndex exists
	fmt.Println("Book after cancel, top:", describe((*asks)[0]))

	// Print the whole book (note: underlying slice is NOT fully sorted —
	// a heap only guarantees the TOP is the best; that's all we ever need)
	fmt.Print("Ask heap contents (unordered beyond the top): ")
	for _, e := range *asks {
		fmt.Printf("[%d @%d x%d] ", e.orderId, e.price, e.quantity)
	}
	fmt.Println()
}

// ============================================================
// 3. DEMO: plain sort.Slice (for reports, one-off ordering)
// ============================================================

func demoSort() {
	fmt.Println("\n========== SORT DEMO (one-off ordering) ==========")

	orders := []*OrderEntry{
		{orderId: 1, price: 102, quantity: 10, createdAt: 1},
		{orderId: 2, price: 98, quantity: 5, createdAt: 2},
		{orderId: 3, price: 100, quantity: 8, createdAt: 3},
		{orderId: 4, price: 98, quantity: 3, createdAt: 4},
	}

	// sort.Slice: sorts a copy-in-place; use when you need everything ordered once.
	sort.Slice(orders, func(i, j int) bool {
		if orders[i].price != orders[j].price {
			return orders[i].price < orders[j].price
		}
		return orders[i].createdAt < orders[j].createdAt
	})
	fmt.Println("Sorted by price asc, FIFO ties:")
	for _, o := range orders {
		fmt.Printf("  %s\n", describe(o))
	}

	// Simple types
	nums := []int{5, 2, 8, 1, 9}
	sort.Ints(nums)
	fmt.Println("sort.Ints:", nums)

	strs := []string{"delta", "alpha", "charlie"}
	sort.Strings(strs)
	fmt.Println("sort.Strings:", strs)

	// Rule of thumb:
	//   sort once, read many           -> sort.Slice
	//   continuous insert/extract-best -> container/heap (the order book case)
}

func describe(e *OrderEntry) string {
	return fmt.Sprintf("order#%d @%d x%d", e.orderId, e.price, e.quantity)
}

func min(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}

func main() {
	demoHeap()
	demoSort()
}
