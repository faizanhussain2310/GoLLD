package main

import (
	"fmt"
	"sync"
)

// Product is an immutable value object.
type Product struct {
	ID    string
	Name  string
	Price int64
}

var productCounter int

func CreateProduct(name string, price int64) *Product {
	productCounter++
	return &Product{
		ID:    fmt.Sprintf("P-%d-%s", productCounter, name),
		Name:  name,
		Price: price,
	}
}

// InventoryManager tracks product stock.
// It owns a mutex and all operations are thread-safe.
type InventoryManager struct {
	stock map[string]int64 // productID -> quantity
	mu    sync.Mutex       // guards stock
}

func NewInventoryManager() *InventoryManager {
	return &InventoryManager{
		stock: make(map[string]int64),
	}
}

// SetStock sets the quantity for a product (used for initial stocking).
func (im *InventoryManager) SetStock(productID string, quantity int64) {
	im.mu.Lock()
	defer im.mu.Unlock()
	im.stock[productID] = quantity
}

// GetStock returns the quantity of a product.
func (im *InventoryManager) GetStock(productID string) int64 {
	im.mu.Lock()
	defer im.mu.Unlock()
	return im.stock[productID]
}

// DeductStock reduces stock by qty. Returns error if insufficient.
func (im *InventoryManager) DeductStock(productID string, qty int64) error {
	im.mu.Lock()
	defer im.mu.Unlock()
	if im.stock[productID] < qty {
		return ErrProductOutOfStock
	}
	im.stock[productID] -= qty
	return nil
}

// GetSnapshot returns a copy of the inventory for display.
// NEVER return the internal map directly — caller could modify it without locking.
func (im *InventoryManager) GetSnapshot() map[string]int64 {
	im.mu.Lock()
	defer im.mu.Unlock()
	copy := make(map[string]int64, len(im.stock))
	for k, v := range im.stock {
		copy[k] = v
	}
	return copy
}
