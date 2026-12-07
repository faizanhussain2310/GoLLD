package main

type CoffeeType int 

const (
	Espresso CoffeeType = iota
	Latte
	Cappuccino
)

type CoffeeItem struct {
	name CoffeeType
	price int64
	ingredients map[int64]int64
}

func NewCoffeeItem(name CoffeeType, price int64, ingredients map[int64]int64) *CoffeeItem {
	return &CoffeeItem{
		name: name,
		price: price,
		ingredients: ingredients,
	}
}

func (c CoffeeItem) Name() CoffeeType {
	return c.name
}

func (c CoffeeItem) Price() int64 {
	return c.price
}

func (c CoffeeItem) Ingredients() map[int64]int64 {
	// Return deep copy to prevent external mutation
	copy := make(map[int64]int64, len(c.ingredients))
	for k, v := range c.ingredients {
		copy[k] = v
	}
	return copy
}


