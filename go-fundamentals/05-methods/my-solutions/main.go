package main

import (
	"fmt"
)

func main() {
	stack := &Stack{}
	
	stack.Push("Hello")
	stack.Push("World")
	stack.Pop()
	
	item, ok := stack.Peek()
	if ok {
		fmt.Println("Peek:", item)
	}
	
	account := BankAccount{
		Owner: "Faizan",
		Balance: 0,
		transactions: []string{},
	}
	fmt.Println(account)
	
	account.Deposit(69)
	account.Withdraw(99)
	fmt.Printf("Current Balance: %f", account.Balance)
	account.Deposit(69)
	account.Statement()
	
	var c Celsius = 25.0
	fmt.Println(c)
	fmt.Printf("ToFahrenheit: %f", c.ToFahrenheit())
	
	var f Fahrenheit = 77.0
	fmt.Println(f)
	fmt.Printf("ToCelsius: %f", f.ToCelsius())
}

type Stack struct {
	items []string
}

func (s *Stack) Push(item string) {
	s.items = append(s.items, item)
}

func (s *Stack) Pop() (string, bool) {
	var zero string
	
	if len(s.items) ==0 {
		return zero, false
	}
	
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item, true
}

func (s *Stack) Peek() (string, bool) {
	var zero string
	
	if len(s.items) == 0 {
		return zero, false
	}
	
	return s.items[len(s.items)-1], true
}

func (s *Stack) Len() int {
	return len(s.items)
}

func (s *Stack) IsEmpty() bool {
	return len(s.items) == 0
}

type BankAccount struct {
	Owner string
	Balance float64
	transactions []string
}

func (account *BankAccount) Deposit(amount float64) {
	if amount < 0 {
		return
	}
	
	account.Balance += amount
	account.transactions = append(account.transactions, fmt.Sprintf("Deposit: %.2f", amount))
}

func (account *BankAccount) Withdraw(amount float64) {
	if amount > account.Balance {
		return
	}
	
	account.Balance -= amount
	account.transactions = append(account.transactions, fmt.Sprintf("Withdraw: %.2f", amount))
}

func (account *BankAccount) Statement() {
	fmt.Println("Statement for", account.Owner)
	for _, t := range account.transactions {
		fmt.Println(t)
	}
}

func (account *BankAccount) String() string {
	return fmt.Sprintf("Bank Account-> Owner: %s", account.Owner)
}

type Celsius float64
type Fahrenheit float64

func (c Celsius) ToFahrenheit() Fahrenheit {
	return Fahrenheit(c*9/5 + 32)
}

func (c Celsius) String() string {
	return "CELSIUS"
}

func (f Fahrenheit) ToCelsius() Celsius {
	return Celsius((f - 32) * 5 / 9)
}

func (f Fahrenheit) String() string {
	return "FAHRENHEIT"
}