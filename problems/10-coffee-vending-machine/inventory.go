package main

type Inventory struct {
	Ingredient map[int64]int64
}

func NewInventory() *Inventory {
	return &Inventory{
		Ingredient: make(map[int64]int64),
	}
}

func (i *Inventory) AddIngredient(ingredient int64, quantity int64) {
	i.Ingredient[ingredient] += quantity
}

func (i *Inventory) RemoveIngredient(ingredient int64, quantity int64) {
	i.Ingredient[ingredient] -= quantity
}

func (i *Inventory) HasIngredient(ingredient int64, quantity int64) bool {
	return i.Ingredient[ingredient] >= quantity
}
