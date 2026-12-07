package main

import "sync/atomic"

type Ingredient struct {
	ID   int64
	Name string
}

var ingredientIDCounter int64

func NewIngredient(name string) *Ingredient {
	return &Ingredient{
		ID:   atomic.AddInt64(&ingredientIDCounter, 1),
		Name: name,
	}
}

func (i *Ingredient) String() string {
	return i.Name
}
