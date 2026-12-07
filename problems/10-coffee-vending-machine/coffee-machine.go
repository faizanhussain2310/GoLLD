package main

import "sync"

type CoffeeVendingMachine interface {
	AddCoffeeItem(coffeeItem *CoffeeItem) error
	AddIngredient(ingredient Ingredient)
	IncreaseIngredientQuantity(ingredientId int64, quantity int64)
	DecreaseIngredientQuantity(ingredientId int64, quantity int64)
	DispenseCoffee(coffeeType CoffeeType, amount int64) (int64, map[Denomination]int64, error)
	GetMenu() []*CoffeeItem
}

type CoffeeMachine struct {
	Inventory *Inventory
	coffeeItemManager *CoffeeItemManager
	denominationManager *DenominationManager
	mu sync.Mutex
}

var _ CoffeeVendingMachine = (*CoffeeMachine)(nil)

func NewCoffeeMachine(inventory *Inventory, coffeeItemManager *CoffeeItemManager, denominationManager *DenominationManager) *CoffeeMachine {
	return &CoffeeMachine{
		Inventory:          inventory,
		coffeeItemManager:  coffeeItemManager,
		denominationManager: denominationManager,
	}
}

func (c *CoffeeMachine) AddCoffeeItem(coffeeItem *CoffeeItem) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	isAlreadyExists := c.coffeeItemManager.CheckItem(coffeeItem.name)
	if isAlreadyExists {
		return ErrCoffeeItemAlreadyExists
	}
	c.coffeeItemManager.AddItem(coffeeItem)
	return nil
}

func (c *CoffeeMachine) AddIngredient(ingredient Ingredient) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Inventory.AddIngredient(ingredient.ID, 0)
}

func (c *CoffeeMachine) IncreaseIngredientQuantity(ingredientId int64, quantity int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Inventory.AddIngredient(ingredientId, quantity)
}

func (c *CoffeeMachine) DecreaseIngredientQuantity(ingredientId int64, quantity int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Inventory.RemoveIngredient(ingredientId, quantity)
}

func (c *CoffeeMachine) DispenseCoffee(coffeeType CoffeeType, amount int64) (int64, map[Denomination]int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	coffeeItem, err := c.coffeeItemManager.GetItem(coffeeType)
	if err != nil {
		return 0, nil, ErrItemNotFound
	}
	
	if amount < coffeeItem.price {
		return 0, nil, ErrInsufficientFunds
	}
	
	returnAmount := amount - coffeeItem.price
	
	// Check ingredients availability
	for ingredient, quantity := range coffeeItem.ingredients {
		if !c.Inventory.HasIngredient(ingredient, quantity) {
			return 0, nil, ErrInsufficientStock
		}
	}
	
	// Check if we can make change
	var denominationChange map[Denomination]int64
	var isPossible bool
	if returnAmount > 0 {
		denominationChange, isPossible = c.denominationManager.CheckForPayment(returnAmount)
		if !isPossible {
			return 0, nil, ErrInsufficientChange
		}
	}
	
	// Deduct ingredients
	for ingredient, quantity := range coffeeItem.ingredients {
		c.Inventory.RemoveIngredient(ingredient, quantity)
	}
	
	// Deduct denominations for change
	for denomination, quantity := range denominationChange {
		c.denominationManager.RemoveDenomination(denomination, quantity)
	}
	
	return returnAmount, denominationChange, nil
}

func (c *CoffeeMachine) GetMenu() []*CoffeeItem {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.coffeeItemManager.GetAllItems()
}
