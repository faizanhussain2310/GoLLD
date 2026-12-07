package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("=== Vending Machine LLD Demo ===")

	// Initialize the machine
	inventory := NewInventoryManager()
	denominations := NewDenominationManager(
		WithInitialChange(map[Denominations]int64{
			FiveHundredRupee: 2,
			HundredRupee:     5,
			FiftyRupee:       10,
			TwentyRupee:      10,
			TenRupee:         20,
			FiveRupee:        20,
			TwoRupee:         50,
			OneRupee:         50,
		}),
	)

	var vm VendingMachineSystem = NewVendingMachine(inventory, denominations)

	// Create products
	coke := CreateProduct("Coke", 40)
	pepsi := CreateProduct("Pepsi", 35)
	water := CreateProduct("Water", 20)
	chips := CreateProduct("Chips", 30)
	chocolate := CreateProduct("Chocolate", 50)

	// Stock the machine
	vm.AddProduct(coke, 10)
	vm.AddProduct(pepsi, 10)
	vm.AddProduct(water, 15)
	vm.AddProduct(chips, 8)
	vm.AddProduct(chocolate, 5)

	fmt.Println("Products stocked:")
	fmt.Printf("  %s (₹%d) - %d units\n", coke.Name, coke.Price, vm.GetStock(coke.ID))
	fmt.Printf("  %s (₹%d) - %d units\n", pepsi.Name, pepsi.Price, vm.GetStock(pepsi.ID))
	fmt.Printf("  %s (₹%d) - %d units\n", water.Name, water.Price, vm.GetStock(water.ID))
	fmt.Printf("  %s (₹%d) - %d units\n", chips.Name, chips.Price, vm.GetStock(chips.ID))
	fmt.Printf("  %s (₹%d) - %d units\n", chocolate.Name, chocolate.Price, vm.GetStock(chocolate.ID))

	// Print initial change
	fmt.Println("\nInitial change available:")
	printChange(vm.GetChangeSnapshot())

	// Scenario 1: Exact payment (no change needed)
	fmt.Println("\n--- Scenario 1: Exact Payment ---")
	bill1, err := vm.Purchase(map[string]int64{coke.ID: 1}, 40)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("✅ %s\n", bill1)
		fmt.Printf("   Stock remaining: %d\n", vm.GetStock(coke.ID))
	}

	// Scenario 2: Payment with change needed
	fmt.Println("\n--- Scenario 2: Payment with Change ---")
	bill2, err := vm.Purchase(map[string]int64{chocolate.ID: 1}, 100)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("✅ %s\n", bill2)
		fmt.Printf("   Change breakdown:\n")
		for denom, qty := range bill2.ChangeBreakdown {
			fmt.Printf("     ₹%d x %d\n", denom, qty)
		}
		fmt.Printf("   Stock remaining: %d\n", vm.GetStock(chocolate.ID))
	}

	// Scenario 3: Multiple items
	fmt.Println("\n--- Scenario 3: Multiple Items ---")
	bill3, err := vm.Purchase(map[string]int64{
		coke.ID:   2,
		chips.ID:  1,
		water.ID:  1,
	}, 150)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	} else {
		fmt.Printf("✅ %s\n", bill3)
		fmt.Printf("   Stock remaining - Coke: %d, Chips: %d, Water: %d\n",
			vm.GetStock(coke.ID), vm.GetStock(chips.ID), vm.GetStock(water.ID))
	}

	// Scenario 4: Insufficient funds
	fmt.Println("\n--- Scenario 4: Insufficient Funds ---")
	_, err = vm.Purchase(map[string]int64{coke.ID: 1}, 30)
	if err != nil {
		fmt.Printf("❌ Expected error: %v\n", err)
	}

	// Scenario 5: Out of stock
	fmt.Println("\n--- Scenario 5: Out of Stock ---")
	// Buy all remaining chips
	vm.Purchase(map[string]int64{chips.ID: 7}, 500) // 7 * 30 = 210
	fmt.Printf("Chips stock after buying 7: %d\n", vm.GetStock(chips.ID))
	_, err = vm.Purchase(map[string]int64{chips.ID: 1}, 50)
	if err != nil {
		fmt.Printf("❌ Expected error: %v\n", err)
	}

	// Scenario 6: Change not available
	fmt.Println("\n--- Scenario 6: Change Not Available ---")
	// Empty all small denominations
	smallDenoms := []Denominations{OneRupee, TwoRupee, FiveRupee}
	for _, d := range smallDenoms {
		vm.AddChange(d, -1000) // Remove more than exists -> goes to 0
	}
	fmt.Println("Small denominations emptied.")
	_, err = vm.Purchase(map[string]int64{water.ID: 1}, 25) // Need ₹5 change
	if err != nil {
		fmt.Printf("❌ Expected error: %v\n", err)
	}

	// Restore change for next scenario
	vm.AddChange(FiveRupee, 20)

	// Scenario 7: Concurrent purchases
	fmt.Println("\n--- Scenario 7: Concurrent Purchases ---")
	vm.AddProduct(coke, 5) // Restock for concurrency test
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			bill, err := vm.Purchase(map[string]int64{coke.ID: 1}, 50)
			if err != nil {
				fmt.Printf("  Goroutine %d: %v\n", n, err)
			} else {
				fmt.Printf("  Goroutine %d: %s\n", n, bill)
			}
		}(i)
	}
	wg.Wait()
	fmt.Printf("Final Coke stock after concurrency test: %d\n", vm.GetStock(coke.ID))

	// Final state
	fmt.Println("\n=== Final Inventory ===")
	for id, qty := range vm.GetInventorySnapshot() {
		fmt.Printf("  %s: %d\n", id, qty)
	}

	fmt.Println("\n=== Final Change Available ===")
	printChange(vm.GetChangeSnapshot())

	fmt.Println("\n=== Demo Complete ===")
}

func printChange(change map[Denominations]int64) {
	for _, denom := range descendingDenominations {
		if qty := change[denom]; qty > 0 {
			fmt.Printf("  ₹%d: %d\n", denom, qty)
		}
	}
}
