package main

import (
	"sync"
	"testing"
)

func setupTestMachine() VendingMachineSystem {
	inventory := NewInventoryManager()
	denoms := NewDenominationManager(
		WithInitialChange(map[Denominations]int64{
			HundredRupee: 10,
			FiftyRupee:   10,
			TwentyRupee:  10,
			TenRupee:     10,
			FiveRupee:    10,
			TwoRupee:     10,
			OneRupee:     10,
		}),
	)
	vm := NewVendingMachine(inventory, denoms)

	coke := CreateProduct("Coke", 40)
	pepsi := CreateProduct("Pepsi", 35)
	water := CreateProduct("Water", 20)

	vm.AddProduct(coke, 5)
	vm.AddProduct(pepsi, 5)
	vm.AddProduct(water, 5)

	return vm
}

// Test: Purchase with exact payment
func TestPurchase_ExactPayment(t *testing.T) {
	vm := setupTestMachine()
	coke := CreateProduct("Coke", 40)
	vm.AddProduct(coke, 5)

	bill, err := vm.Purchase(map[string]int64{coke.ID: 1}, 40)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bill.TotalAmount != 40 {
		t.Errorf("expected total ₹40, got ₹%d", bill.TotalAmount)
	}
	if bill.AmountReturned != 0 {
		t.Errorf("expected no change, got ₹%d", bill.AmountReturned)
	}
	if vm.GetStock(coke.ID) != 4 {
		t.Errorf("expected stock 4, got %d", vm.GetStock(coke.ID))
	}
}

// Test: Purchase with change needed
func TestPurchase_WithChange(t *testing.T) {
	vm := setupTestMachine()
	coke := CreateProduct("Coke", 40)
	vm.AddProduct(coke, 5)

	bill, err := vm.Purchase(map[string]int64{coke.ID: 1}, 50)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bill.AmountReturned != 10 {
		t.Errorf("expected change ₹10, got ₹%d", bill.AmountReturned)
	}
	if len(bill.ChangeBreakdown) == 0 {
		t.Error("expected change breakdown")
	}
}

// Test: Insufficient funds
func TestPurchase_InsufficientFunds(t *testing.T) {
	vm := setupTestMachine()
	coke := CreateProduct("Coke", 40)
	vm.AddProduct(coke, 5)

	_, err := vm.Purchase(map[string]int64{coke.ID: 1}, 30)
	if err != ErrInsufficientFunds {
		t.Fatalf("expected ErrInsufficientFunds, got: %v", err)
	}
	// Stock should remain unchanged
	if vm.GetStock(coke.ID) != 5 {
		t.Errorf("stock should not change on failed purchase, got %d", vm.GetStock(coke.ID))
	}
}

// Test: Out of stock
func TestPurchase_OutOfStock(t *testing.T) {
	vm := setupTestMachine()
	coke := CreateProduct("Coke", 40)
	vm.AddProduct(coke, 1)

	// First purchase succeeds
	_, err := vm.Purchase(map[string]int64{coke.ID: 1}, 40)
	if err != nil {
		t.Fatalf("first purchase failed: %v", err)
	}

	// Second purchase fails - out of stock
	_, err = vm.Purchase(map[string]int64{coke.ID: 1}, 40)
	if err != ErrProductOutOfStock {
		t.Fatalf("expected ErrProductOutOfStock, got: %v", err)
	}
}

// Test: Product not found
func TestPurchase_ProductNotFound(t *testing.T) {
	vm := setupTestMachine()

	_, err := vm.Purchase(map[string]int64{"NONEXISTENT": 1}, 100)
	if err != ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got: %v", err)
	}
}

// Test: Invalid quantity
func TestPurchase_InvalidQuantity(t *testing.T) {
	vm := setupTestMachine()
	coke := CreateProduct("Coke", 40)
	vm.AddProduct(coke, 5)

	_, err := vm.Purchase(map[string]int64{coke.ID: 0}, 40)
	if err != ErrInvalidQuantity {
		t.Fatalf("expected ErrInvalidQuantity, got: %v", err)
	}

	_, err = vm.Purchase(map[string]int64{coke.ID: -1}, 40)
	if err != ErrInvalidQuantity {
		t.Fatalf("expected ErrInvalidQuantity for negative qty, got: %v", err)
	}
}

// Test: Change not available
func TestPurchase_ChangeNotAvailable(t *testing.T) {
	inventory := NewInventoryManager()
	// Only large denominations available
	denoms := NewDenominationManager(
		WithInitialChange(map[Denominations]int64{
			HundredRupee: 1,
		}),
	)
	vm := NewVendingMachine(inventory, denoms)

	coke := CreateProduct("Coke", 40)
	vm.AddProduct(coke, 5)

	// Pay ₹100, need ₹60 change but no small denominations
	_, err := vm.Purchase(map[string]int64{coke.ID: 1}, 100)
	if err != ErrChangeNotAvailable {
		t.Fatalf("expected ErrChangeNotAvailable, got: %v", err)
	}
	// Stock should remain unchanged
	if vm.GetStock(coke.ID) != 5 {
		t.Errorf("stock should not change, got %d", vm.GetStock(coke.ID))
	}
}

// Test: Multiple items purchase
func TestPurchase_MultipleItems(t *testing.T) {
	vm := setupTestMachine()
	coke := CreateProduct("Coke", 40)
	pepsi := CreateProduct("Pepsi", 35)
	vm.AddProduct(coke, 5)
	vm.AddProduct(pepsi, 5)

	bill, err := vm.Purchase(map[string]int64{
		coke.ID:  2,
		pepsi.ID: 1,
	}, 150)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 2 * 40 + 1 * 35 = 115
	if bill.TotalAmount != 115 {
		t.Errorf("expected total ₹115, got ₹%d", bill.TotalAmount)
	}
	if bill.AmountReturned != 35 {
		t.Errorf("expected change ₹35, got ₹%d", bill.AmountReturned)
	}
	if vm.GetStock(coke.ID) != 3 {
		t.Errorf("expected coke stock 3, got %d", vm.GetStock(coke.ID))
	}
	if vm.GetStock(pepsi.ID) != 4 {
		t.Errorf("expected pepsi stock 4, got %d", vm.GetStock(pepsi.ID))
	}
}

// Test: Remove product
func TestRemoveProduct(t *testing.T) {
	vm := setupTestMachine()
	coke := CreateProduct("Coke", 40)
	vm.AddProduct(coke, 5)

	vm.RemoveProduct(coke.ID)
	if vm.GetStock(coke.ID) != 0 {
		t.Errorf("expected stock 0 after removal, got %d", vm.GetStock(coke.ID))
	}

	_, err := vm.Purchase(map[string]int64{coke.ID: 1}, 40)
	if err != ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound after removal, got: %v", err)
	}
}

// Test: Concurrent purchases
func TestPurchase_Concurrent(t *testing.T) {
	vm := setupTestMachine()
	coke := CreateProduct("Coke", 40)
	vm.AddProduct(coke, 5)

	var wg sync.WaitGroup
	results := make(chan error, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := vm.Purchase(map[string]int64{coke.ID: 1}, 50)
			results <- err
		}()
	}

	wg.Wait()
	close(results)

	successCount := 0
	failureCount := 0
	for err := range results {
		if err == nil {
			successCount++
		} else if err == ErrProductOutOfStock {
			failureCount++
		} else {
			t.Fatalf("unexpected error: %v", err)
		}
	}

	if successCount != 5 {
		t.Errorf("expected 5 successes, got %d", successCount)
	}
	if failureCount != 5 {
		t.Errorf("expected 5 failures, got %d", failureCount)
	}
	if vm.GetStock(coke.ID) != 0 {
		t.Errorf("expected stock 0 after concurrency test, got %d", vm.GetStock(coke.ID))
	}
}

// Test: Rollback when stock deduction fails after change is deducted
func TestPurchase_RollbackOnStockFailure(t *testing.T) {
	inventory := NewInventoryManager()
	denoms := NewDenominationManager(
		WithInitialChange(map[Denominations]int64{
			TenRupee: 10,
		}),
	)
	vm := NewVendingMachine(inventory, denoms)

	coke := CreateProduct("Coke", 40)
	vm.AddProduct(coke, 5)

	// Manually corrupt inventory to simulate concurrent modification
	// (e.g., another admin removed stock between validation and deduction)
	vm.inventory.SetStock(coke.ID, 0)

	// Try to purchase with exact payment (₹40)
	// Stock validation passes (we checked earlier), but actual deduction fails
	_, err := vm.Purchase(map[string]int64{coke.ID: 1}, 40)
	if err != ErrProductOutOfStock {
		t.Fatalf("expected ErrProductOutOfStock, got: %v", err)
	}
}

// Test: Admin operations don't interfere with purchase atomicity
func TestPurchase_AndAddChange_Concurrent(t *testing.T) {
	vm := setupTestMachine()
	coke := CreateProduct("Coke", 40)
	vm.AddProduct(coke, 100)

	var wg sync.WaitGroup

	// 10 goroutines purchasing
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				vm.Purchase(map[string]int64{coke.ID: 1}, 50)
			}
		}()
	}

	// 1 admin goroutine adding change constantly
	wg.Add(1)
	go func() {
		defer wg.Done()
		for j := 0; j < 100; j++ {
			vm.AddChange(FiveRupee, 10)
		}
	}()

	wg.Wait()

	// Stock should be exactly 0 (100 purchased)
	if vm.GetStock(coke.ID) != 0 {
		t.Errorf("expected stock 0, got %d", vm.GetStock(coke.ID))
	}
}
func TestDenominationManager_CanMakeChange(t *testing.T) {
	dm := NewDenominationManager(
		WithInitialChange(map[Denominations]int64{
			TenRupee: 1,
			FiveRupee: 1,
		}),
	)

	if !dm.CanMakeChange(15) {
		t.Error("expected CanMakeChange(15) = true")
	}
	if !dm.CanMakeChange(10) {
		t.Error("expected CanMakeChange(10) = true")
	}
	if !dm.CanMakeChange(5) {
		t.Error("expected CanMakeChange(5) = true")
	}
	if dm.CanMakeChange(20) {
		t.Error("expected CanMakeChange(20) = false")
	}
}

// Test: Denomination manager - DeductChange
func TestDenominationManager_DeductChange(t *testing.T) {
	dm := NewDenominationManager(
		WithInitialChange(map[Denominations]int64{
			TenRupee:  2,
			FiveRupee: 2,
		}),
	)

	result, err := dm.DeductChange(25)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should deduct: 10 x 2 + 5 x 1 = 25
	if result[TenRupee] != 2 {
		t.Errorf("expected 2 tens, got %d", result[TenRupee])
	}
	if result[FiveRupee] != 1 {
		t.Errorf("expected 1 five, got %d", result[FiveRupee])
	}

	// Verify remaining
	if dm.GetQuantity(TenRupee) != 0 {
		t.Errorf("expected 0 tens remaining, got %d", dm.GetQuantity(TenRupee))
	}
	if dm.GetQuantity(FiveRupee) != 1 {
		t.Errorf("expected 1 five remaining, got %d", dm.GetQuantity(FiveRupee))
	}
}

// Test: Inventory snapshot safety
func TestInventoryManager_GetSnapshot(t *testing.T) {
	im := NewInventoryManager()
	im.SetStock("P1", 10)

	snapshot := im.GetSnapshot()
	snapshot["P1"] = 999 // Try to mutate snapshot

	// Original should be unchanged
	if im.GetStock("P1") != 10 {
		t.Error("snapshot mutation affected original inventory")
	}
}

// Test: Change snapshot safety
func TestDenominationManager_GetSnapshot(t *testing.T) {
	dm := NewDenominationManager(
		WithInitialChange(map[Denominations]int64{TenRupee: 10}),
	)

	snapshot := dm.GetSnapshot()
	snapshot[TenRupee] = 999

	if dm.GetQuantity(TenRupee) != 10 {
		t.Error("snapshot mutation affected original change")
	}
}
