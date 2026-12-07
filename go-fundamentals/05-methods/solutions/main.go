// Solutions: Topic 05 — Methods on Structs
// Run: cd go-fundamentals && go run ./05-methods/solutions/
package main

import "fmt"

// --- Solution 1: Stack for strings ---

type Stack struct {
	items []string
}

// Push adds to top — pointer receiver: mutates items
func (s *Stack) Push(item string) {
	s.items = append(s.items, item)
}

// Pop removes and returns top — pointer receiver: mutates items
func (s *Stack) Pop() (string, bool) {
	if len(s.items) == 0 {
		return "", false
	}
	top := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return top, true
}

// Peek returns top without removing — could be value receiver, but pointer for consistency
func (s *Stack) Peek() (string, bool) {
	if len(s.items) == 0 {
		return "", false
	}
	return s.items[len(s.items)-1], true
}

// Len returns item count — pointer for consistency (even though read-only)
func (s *Stack) Len() int {
	return len(s.items)
}

// IsEmpty returns whether stack is empty
func (s *Stack) IsEmpty() bool {
	return len(s.items) == 0
}

// --- Solution 2: BankAccount with pointer receiver ---

type BankAccount struct {
	Owner        string
	Balance      float64
	transactions []string
}

func NewBankAccount(owner string, initial float64) *BankAccount {
	return &BankAccount{Owner: owner, Balance: initial}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be positive, got %.2f", amount)
	}
	a.Balance += amount
	a.transactions = append(a.transactions, fmt.Sprintf("+%.2f", amount))
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: have %.2f, want %.2f", a.Balance, amount)
	}
	a.Balance -= amount
	a.transactions = append(a.transactions, fmt.Sprintf("-%.2f", amount))
	return nil
}

func (a *BankAccount) Statement() string {
	result := fmt.Sprintf("Account[%s] transactions:\n", a.Owner)
	for _, t := range a.transactions {
		result += "  " + t + "\n"
	}
	return result
}

func (a *BankAccount) String() string {
	return fmt.Sprintf("Account[%s]: $%.2f", a.Owner, a.Balance)
}

// --- Solution 3: Temperature type ---

type Celsius float64
type Fahrenheit float64

func (c Celsius) ToFahrenheit() Fahrenheit {
	return Fahrenheit(c*9/5 + 32)
}

func (c Celsius) String() string {
	return fmt.Sprintf("%.1f°C", float64(c))
}

func (f Fahrenheit) ToCelsius() Celsius {
	return Celsius((f - 32) * 5 / 9)
}

func (f Fahrenheit) String() string {
	return fmt.Sprintf("%.1f°F", float64(f))
}

func printTemp(t fmt.Stringer) {
	fmt.Println("temperature:", t.String())
}

func main() {
	// Solution 1
	fmt.Println("=== Solution 1: Stack ===")
	s := &Stack{}
	fmt.Println("IsEmpty:", s.IsEmpty()) // true
	s.Push("first")
	s.Push("second")
	s.Push("third")
	fmt.Println("Len:", s.Len()) // 3

	top, _ := s.Peek()
	fmt.Println("Peek:", top) // "third"

	v, ok := s.Pop()
	fmt.Println("Pop:", v, ok) // "third", true
	fmt.Println("Len after pop:", s.Len()) // 2

	// Solution 2
	fmt.Println("\n=== Solution 2: BankAccount ===")
	acc := BankAccount{Owner: "Bob", Balance: 500.0}
	acc.Deposit(200)    // auto-dereferences: (&acc).Deposit(200)
	acc.Withdraw(100)
	fmt.Println(acc)   // calls String() via fmt.Stringer
	fmt.Print(acc.Statement())

	// Solution 3
	fmt.Println("=== Solution 3: Temperature ===")
	c := Celsius(100)
	f := c.ToFahrenheit()
	printTemp(c) // "100.0°C"
	printTemp(f) // "212.0°F"
	fmt.Printf("%.1f°C → %.1f°F\n", float64(c), float64(f))
	fmt.Printf("%.1f°F → %.1f°C\n", float64(f), float64(f.ToCelsius()))
}
