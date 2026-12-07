package main

type Denomination int64

const (
	Denomination1 Denomination = 1
	Denomination2 Denomination = 2
	Denomination5 Denomination = 5
	Denomination10 Denomination = 10
	Denomination20 Denomination = 20
	Denomination50 Denomination = 50
	Denomination100 Denomination = 100
	Denomination200 Denomination = 200
	Denomination500 Denomination = 500
)

var denominationInDecreaseingOrder = []Denomination {
	Denomination500,
	Denomination200,
	Denomination100,
	Denomination50,
	Denomination20,
	Denomination10,
	Denomination5,
	Denomination2,
	Denomination1,
}