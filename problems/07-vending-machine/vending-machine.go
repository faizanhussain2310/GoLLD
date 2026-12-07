package main

import (
	"sync"
	"time"
)

// VendingMachineSystem defines the public contract.
type VendingMachineSystem interface {
	AddProduct(product *Product, quantity int64)
	RemoveProduct(productID string)
	GetStock(productID string) int64
	GetInventorySnapshot() map[string]int64
	AddChange(denom Denominations, qty int64)
	GetChangeSnapshot() map[Denominations]int64
	Purchase(items map[string]int64, amountPaid int64) (*Bill, error)
}

var _ VendingMachineSystem = (*VendingMachine)(nil)

// VendingMachine coordinates inventory, denominations, and purchases.
// It holds ONE mutex to ensure atomicity across the entire purchase operation.
type VendingMachine struct {
	catalog       map[string]*Product // productID -> Product (for price lookup)
	inventory     *InventoryManager
	denominations *DenominationManager
	mu            sync.Mutex
}

func NewVendingMachine(inventory *InventoryManager, denominations *DenominationManager) *VendingMachine {
	return &VendingMachine{
		catalog:       make(map[string]*Product),
		inventory:     inventory,
		denominations: denominations,
	}
}

// AddProduct adds or restocks a product.
func (vm *VendingMachine) AddProduct(product *Product, quantity int64) {
	vm.mu.Lock()
	defer vm.mu.Unlock()
	vm.catalog[product.ID] = product
	vm.inventory.SetStock(product.ID, quantity)
}

// RemoveProduct removes a product entirely.
func (vm *VendingMachine) RemoveProduct(productID string) {
	vm.mu.Lock()
	defer vm.mu.Unlock()
	delete(vm.catalog, productID)
	vm.inventory.SetStock(productID, 0)
}

// GetStock returns current stock for a product.
func (vm *VendingMachine) GetStock(productID string) int64 {
	return vm.inventory.GetStock(productID)
}

// GetInventorySnapshot returns a copy of all inventory.
func (vm *VendingMachine) GetInventorySnapshot() map[string]int64 {
	return vm.inventory.GetSnapshot()
}

// AddChange adds coins/notes to the machine.
// Note: We don't lock vm.mu because this is an admin operation.
// If an admin adds change during a purchase, DenominationManager's own
// mutex ensures consistency. However, the change might not be available
// for the current purchase if added after CanMakeChange check.
// For production, consider making AddChange atomic with Purchase by
// acquiring vm.mu first.
func (vm *VendingMachine) AddChange(denom Denominations, qty int64) {
	vm.denominations.AddChange(denom, qty)
}

// GetChangeSnapshot returns a copy of available change.
func (vm *VendingMachine) GetChangeSnapshot() map[Denominations]int64 {
	return vm.denominations.GetSnapshot()
}

// Purchase is the core operation. It atomically:
// 1. Validates items are in stock
// 2. Calculates total cost (price × quantity)
// 3. Validates amount paid ≥ total
// 4. Deducts stock
// 5. Deducts change (if needed)
// 6. Returns a Bill
//
// If any step fails after step 4, it rolls back previous deductions.
func (vm *VendingMachine) Purchase(items map[string]int64, amountPaid int64) (*Bill, error) {
	vm.mu.Lock()
	defer vm.mu.Unlock()

	// Step 1: Validate items and calculate total
	var totalAmount int64
	for productID, qty := range items {
		if qty <= 0 {
			return nil, ErrInvalidQuantity
		}

		product, exists := vm.catalog[productID]
		if !exists {
			return nil, ErrProductNotFound
		}

		stock := vm.inventory.GetStock(productID)
		if stock < qty {
			return nil, ErrProductOutOfStock
		}

		totalAmount += product.Price * qty
	}

	// Step 2: Validate amount paid
	if amountPaid < totalAmount {
		return nil, ErrInsufficientFunds
	}

	// Step 3: Deduct stock FIRST
	// We deduct stock before change because restoring stock is simpler
	// (just add back). Restoring change would require tracking what we took.
	for productID, qty := range items {
		if err := vm.inventory.DeductStock(productID, qty); err != nil {
			return nil, err
		}
	}

	// Step 4: Deduct change
	changeAmount := amountPaid - totalAmount
	var changeBreakdown map[Denominations]int64
	if changeAmount > 0 {
		var err error
		changeBreakdown, err = vm.denominations.DeductChange(changeAmount)
		if err != nil {
			// CRITICAL: Roll back stock deductions!
			// This prevents losing stock when we can't give change.
			for productID, qty := range items {
				vm.inventory.SetStock(productID, vm.inventory.GetStock(productID)+qty)
			}
			return nil, err
		}
	}

	// Step 5: Generate bill
	bill := &Bill{
		ID:              generateBillID(),
		Items:           items,
		TotalAmount:     totalAmount,
		AmountReceived:  amountPaid,
		ChangeBreakdown: changeBreakdown,
		AmountReturned:  changeAmount,
		CreatedAt:       time.Now(),
	}

	return bill, nil
}
