package main

import "sync"

// Cart: one user, one lock. Different carts never contend.
// Money is int64 cents everywhere — no floats near money.
type Cart struct {
	mu    sync.Mutex
	uid   string
	items map[string]*CartItem // productID -> line
}

func NewCart(userID string) *Cart {
	return &Cart{uid: userID, items: make(map[string]*CartItem)}
}

func (c *Cart) AddItem(p Product, qty int) error {
	if qty <= 0 {
		return ErrInvalidQty
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if it, ok := c.items[p.ID]; ok {
		it.Qty += qty
		return nil
	}
	c.items[p.ID] = &CartItem{Product: p, Qty: qty}
	return nil
}

func (c *Cart) RemoveItem(productID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.items[productID]; !ok {
		return ErrItemNotFound
	}
	delete(c.items, productID)
	return nil
}

func (c *Cart) UpdateQty(productID string, qty int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	it, ok := c.items[productID]
	if !ok {
		return ErrItemNotFound
	}
	if qty <= 0 {
		delete(c.items, productID)
		return nil
	}
	it.Qty = qty
	return nil
}

func (c *Cart) Subtotal() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	var sub int64
	for _, it := range c.items {
		sub += it.LineTotal()
	}
	return sub
}

// Snapshot returns copies — never hand out the live map.
func (c *Cart) Snapshot() []CartItem {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]CartItem, 0, len(c.items))
	for _, it := range c.items {
		out = append(out, *it)
	}
	return out
}

func (c *Cart) IsEmpty() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.items) == 0
}

func (c *Cart) clear() { // caller must hold mu — checkout owns the clear
	for id := range c.items {
		delete(c.items, id)
	}
}
