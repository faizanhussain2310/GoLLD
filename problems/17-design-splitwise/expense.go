package main

import (
	"sync"
	"sync/atomic"
)

type Expense struct {
	id          int32
	description string
	groupId     int32
	ExpenseSplitByStrategy strategyPatternForCalculation
}

var incrementalExpenseId int32

func CreateNewExpense(description string, groupId int32, strategy strategyPatternForCalculation) *Expense {
	return &Expense{
		id:          atomic.AddInt32(&incrementalExpenseId, 1),
		description: description,
		groupId:     groupId,
		ExpenseSplitByStrategy: strategy,
	}
}

type ExpenseManager struct {
	expenses map[int32]*Expense
	mu       sync.RWMutex
}

func NewExpenseManager() *ExpenseManager {
	return &ExpenseManager{
		expenses: make(map[int32]*Expense),
	}
}

func (m *ExpenseManager) AddExpense(description string, groupId int32, strategy strategyPatternForCalculation) int32 {
	m.mu.Lock()
	defer m.mu.Unlock()
	expense := CreateNewExpense(description, groupId, strategy)
	m.expenses[expense.id] = expense
	return expense.id
}

func (m *ExpenseManager) AddExpenseChecked(description string, groupId int32, strategy strategyPatternForCalculation) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	expense := CreateNewExpense(description, groupId, strategy)
	m.expenses[expense.id] = expense
	return nil
}