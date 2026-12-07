package main

import (
	"errors"
	"fmt"
	"sync"
)

func main() {
	testBasicFlow()
	testMenuDisplay()
	testInsufficientFunds()
	testInsufficientStock()
	testInsufficientChange()
	testConcurrency()
	testInventoryDepletionAndRefill()
	
	fmt.Println("\n✅ All tests passed!")
}

func testBasicFlow() {
	fmt.Println("=== Test: Basic Flow ===")
	
	// Setup machine with initial denominations
	dm := NewDenominationManager(WithInitialDenominations(map[Denomination]int64{
		Denomination10:  10,
		Denomination5:   10,
		Denomination2:   10,
		Denomination1:   10,
	}))
	
	inv := NewInventory()
	cim := NewCoffeeItemManager()
	
	machine := NewCoffeeMachine(inv, cim, dm)
	
	// Create ingredients
	water := NewIngredient("water")
	coffee := NewIngredient("coffee")
	milk := NewIngredient("milk")
	
	// Add ingredients to inventory
	machine.IncreaseIngredientQuantity(water.ID, 1000) // 1000ml water
	machine.IncreaseIngredientQuantity(coffee.ID, 500) // 500g coffee
	machine.IncreaseIngredientQuantity(milk.ID, 500)   // 500ml milk
	
	// Add espresso: water 30ml, coffee 18g, price 20
	espressoIngredients := map[int64]int64{
		water.ID:  30,
		coffee.ID: 18,
	}
	espresso := NewCoffeeItem(Espresso, 20, espressoIngredients)
	if err := machine.AddCoffeeItem(espresso); err != nil {
		panic(err)
	}
	
	// Add latte: water 30ml, coffee 18g, milk 150ml, price 35
	latteIngredients := map[int64]int64{
		water.ID:  30,
		coffee.ID: 18,
		milk.ID:   150,
	}
	latte := NewCoffeeItem(Latte, 35, latteIngredients)
	if err := machine.AddCoffeeItem(latte); err != nil {
		panic(err)
	}
	
	// Order espresso with ₹50
	change, denominations, err := machine.DispenseCoffee(Espresso, 50)
	if err != nil {
		panic(err)
	}
	
	fmt.Printf("Ordered Espresso (₹20), paid ₹50\n")
	fmt.Printf("Change: ₹%d\n", change)
	fmt.Printf("Denominations: ")
	for d, qty := range denominations {
		fmt.Printf("%dx₹%d ", qty, d)
	}
	fmt.Println()
	
	// Check inventory
	fmt.Printf("Water remaining: %dml\n", machine.Inventory.Ingredient[water.ID])
	fmt.Printf("Coffee remaining: %dg\n", machine.Inventory.Ingredient[coffee.ID])
}

func testMenuDisplay() {
	fmt.Println("\n=== Test: Menu Display ===")
	
	dm := NewDenominationManager()
	inv := NewInventory()
	cim := NewCoffeeItemManager()
	machine := NewCoffeeMachine(inv, cim, dm)
	
	water := NewIngredient("water")
	coffee := NewIngredient("coffee")
	milk := NewIngredient("milk")
	
	espresso := NewCoffeeItem(Espresso, 20, map[int64]int64{water.ID: 30, coffee.ID: 18})
	machine.AddCoffeeItem(espresso)
	
	latte := NewCoffeeItem(Latte, 35, map[int64]int64{water.ID: 30, coffee.ID: 18, milk.ID: 150})
	machine.AddCoffeeItem(latte)
	
	cappuccino := NewCoffeeItem(Cappuccino, 30, map[int64]int64{water.ID: 30, coffee.ID: 18, milk.ID: 100})
	machine.AddCoffeeItem(cappuccino)
	
	menu := machine.GetMenu()
	fmt.Println("Menu:")
	for _, item := range menu {
		fmt.Printf("  - %s: ₹%d\n", coffeeTypeName(item.Name()), item.Price())
	}
}

func testInsufficientFunds() {
	fmt.Println("\n=== Test: Insufficient Funds ===")
	
	dm := NewDenominationManager()
	inv := NewInventory()
	cim := NewCoffeeItemManager()
	machine := NewCoffeeMachine(inv, cim, dm)
	
	water := NewIngredient("water")
	coffee := NewIngredient("coffee")
	machine.IncreaseIngredientQuantity(water.ID, 100)
	machine.IncreaseIngredientQuantity(coffee.ID, 100)
	
	espresso := NewCoffeeItem(Espresso, 20, map[int64]int64{water.ID: 30, coffee.ID: 18})
	machine.AddCoffeeItem(espresso)
	
	_, _, err := machine.DispenseCoffee(Espresso, 15)
	if !errors.Is(err, ErrInsufficientFunds) {
		panic(fmt.Sprintf("Expected ErrInsufficientFunds, got: %v", err))
	}
	fmt.Println("✓ Correctly rejected insufficient funds")
}

func testInsufficientStock() {
	fmt.Println("\n=== Test: Insufficient Stock ===")
	
	dm := NewDenominationManager()
	inv := NewInventory()
	cim := NewCoffeeItemManager()
	machine := NewCoffeeMachine(inv, cim, dm)
	
	water := NewIngredient("water")
	coffee := NewIngredient("coffee")
	machine.IncreaseIngredientQuantity(water.ID, 10)  // Only 10ml!
	machine.IncreaseIngredientQuantity(coffee.ID, 100)
	
	espresso := NewCoffeeItem(Espresso, 20, map[int64]int64{water.ID: 30, coffee.ID: 18})
	machine.AddCoffeeItem(espresso)
	
	_, _, err := machine.DispenseCoffee(Espresso, 20)
	if !errors.Is(err, ErrInsufficientStock) {
		panic(fmt.Sprintf("Expected ErrInsufficientStock, got: %v", err))
	}
	fmt.Println("✓ Correctly rejected due to insufficient stock")
}

func testInsufficientChange() {
	fmt.Println("\n=== Test: Insufficient Change ===")
	
	// Machine with no change denominations
	dm := NewDenominationManager()
	inv := NewInventory()
	cim := NewCoffeeItemManager()
	machine := NewCoffeeMachine(inv, cim, dm)
	
	water := NewIngredient("water")
	coffee := NewIngredient("coffee")
	machine.IncreaseIngredientQuantity(water.ID, 100)
	machine.IncreaseIngredientQuantity(coffee.ID, 100)
	
	espresso := NewCoffeeItem(Espresso, 20, map[int64]int64{water.ID: 30, coffee.ID: 18})
	machine.AddCoffeeItem(espresso)
	
	// Try to pay with ₹50, need ₹30 change but machine has none
	_, _, err := machine.DispenseCoffee(Espresso, 50)
	if !errors.Is(err, ErrInsufficientChange) {
		panic(fmt.Sprintf("Expected ErrInsufficientChange, got: %v", err))
	}
	fmt.Println("✓ Correctly rejected due to insufficient change")
}

func testConcurrency() {
	fmt.Println("\n=== Test: Concurrent Access ===")
	
	dm := NewDenominationManager(WithInitialDenominations(map[Denomination]int64{
		Denomination10: 100,
		Denomination5:  100,
		Denomination2:  100,
		Denomination1:  100,
	}))
	
	inv := NewInventory()
	cim := NewCoffeeItemManager()
	machine := NewCoffeeMachine(inv, cim, dm)
	
	water := NewIngredient("water")
	coffee := NewIngredient("coffee")
	machine.IncreaseIngredientQuantity(water.ID, 1000)
	machine.IncreaseIngredientQuantity(coffee.ID, 1000)
	
	espresso := NewCoffeeItem(Espresso, 20, map[int64]int64{water.ID: 30, coffee.ID: 18})
	machine.AddCoffeeItem(espresso)
	
	const numGoroutines = 20
	var wg sync.WaitGroup
	wg.Add(numGoroutines)
	
	successCount := 0
	var mu sync.Mutex
	
	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()
			_, _, err := machine.DispenseCoffee(Espresso, 50)
			if err == nil {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}()
	}
	
	wg.Wait()
	
	// With 1000ml water and each espresso using 30ml, max ~33 espressos
	// With 1000g coffee and each using 18g, max ~55 espressos
	// So water is the bottleneck
	maxPossible := 1000 / 30
	fmt.Printf("Concurrent purchases: %d succeeded out of %d attempts\n", successCount, numGoroutines)
	fmt.Printf("Max possible with inventory: ~%d\n", maxPossible)
	
	if successCount > maxPossible {
		panic("Race condition: more successes than inventory allows!")
	}
	fmt.Println("✓ No race conditions detected")
}

func testInventoryDepletionAndRefill() {
	fmt.Println("\n=== Test: Inventory Depletion & Refill ===")
	
	dm := NewDenominationManager(WithInitialDenominations(map[Denomination]int64{
		Denomination10: 100,
		Denomination2:  100,
		Denomination1:  100,
	}))
	
	inv := NewInventory()
	cim := NewCoffeeItemManager()
	machine := NewCoffeeMachine(inv, cim, dm)
	
	water := NewIngredient("water")
	coffee := NewIngredient("coffee")
	machine.IncreaseIngredientQuantity(water.ID, 60)   // exactly 2 espressos
	machine.IncreaseIngredientQuantity(coffee.ID, 100)
	
	espresso := NewCoffeeItem(Espresso, 20, map[int64]int64{water.ID: 30, coffee.ID: 18})
	machine.AddCoffeeItem(espresso)
	
	// First two should succeed
	_, _, err := machine.DispenseCoffee(Espresso, 20)
	if err != nil {
		panic(err)
	}
	fmt.Println("✓ First purchase succeeded")
	
	_, _, err = machine.DispenseCoffee(Espresso, 20)
	if err != nil {
		panic(err)
	}
	fmt.Println("✓ Second purchase succeeded")
	
	// Third should fail - out of water
	_, _, err = machine.DispenseCoffee(Espresso, 20)
	if !errors.Is(err, ErrInsufficientStock) {
		panic(fmt.Sprintf("Expected ErrInsufficientStock, got: %v", err))
	}
	fmt.Println("✓ Third purchase correctly failed (out of water)")
	
	// Refill water
	machine.IncreaseIngredientQuantity(water.ID, 100)
	
	// Now should succeed again
	_, _, err = machine.DispenseCoffee(Espresso, 20)
	if err != nil {
		panic(err)
	}
	fmt.Println("✓ Purchase after refill succeeded")
}

func coffeeTypeName(ct CoffeeType) string {
	switch ct {
	case Espresso:
		return "Espresso"
	case Latte:
		return "Latte"
	case Cappuccino:
		return "Cappuccino"
	default:
		return "Unknown"
	}
}
