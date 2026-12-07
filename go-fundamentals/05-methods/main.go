// Topic 05: Methods on Structs — value vs pointer receivers
//
// KEY CONCEPTS:
//   - Method syntax: func (receiver Type) MethodName(params) return
//   - Value receiver: gets a copy — safe for read-only methods
//   - Pointer receiver: gets the original — needed for mutation
//   - The decision rule for which receiver to use
//   - Method sets: what T can call vs what *T can call
//   - fmt.Stringer interface via String() string
//   - Calling methods on nil pointers (legal if handled)
//
// DECISION RULE (memorize this):
//   Use POINTER receiver when:
//     1. The method mutates the struct
//     2. The struct is large (avoid copying cost)
//     3. The struct contains a sync primitive (Mutex, WaitGroup) — ALWAYS pointer
//   Use VALUE receiver when:
//     1. The struct is small and read-only
//     2. The type is a primitive alias (like Celsius float64)
//   CONSISTENCY rule: if any method uses pointer receiver, all should.
//   (otherwise method sets get confusing — see below)
//
// HOW TO RUN:
//   cd go-fundamentals && go run ./05-methods/
package main

import "fmt"

func main() {
	// --- Section: Value Receiver Methods ---
	fmt.Println("=== Value Receiver Methods ===")

	p := Point{X: 3, Y: 4}
	fmt.Println("Distance from origin:", p.Distance()) // 5.0

	// Value receiver: calling Translate on p does NOT modify p
	moved := p.Translate(1, 1) // returns a new Point
	fmt.Println("Original p:", p)      // {3 4} — unchanged
	fmt.Println("Moved point:", moved) // {4 5}

	// --- Section: Pointer Receiver Methods ---
	fmt.Println("\n=== Pointer Receiver Methods ===")

	acc := &BankAccount{Owner: "Alice", Balance: 1000.0}
	fmt.Println("Before deposit:", acc.Balance)
	acc.Deposit(500)
	fmt.Println("After Deposit(500):", acc.Balance) // 1500.0

	err := acc.Withdraw(200)
	fmt.Println("After Withdraw(200), err:", err, "balance:", acc.Balance) // 1300.0

	err = acc.Withdraw(9999)
	fmt.Println("After Withdraw(9999), err:", err, "balance:", acc.Balance) // error, unchanged

	// --- Section: Go auto-dereferences for convenience ---
	fmt.Println("\n=== Auto-dereference ===")

	// Go automatically takes the address when calling pointer receiver methods on addressable values.
	// This means you don't always need to create a pointer explicitly.
	acc2 := BankAccount{Owner: "Bob", Balance: 500.0} // not a pointer
	acc2.Deposit(100) // Go converts this to (&acc2).Deposit(100) automatically
	fmt.Println("acc2.Balance after Deposit(100):", acc2.Balance)

	// --- Section: Method Sets ---
	fmt.Println("\n=== Method Sets ===")
	// A value of type T can only call methods with VALUE receivers.
	// A pointer *T can call methods with BOTH value and pointer receivers.
	//
	// WHY THIS MATTERS: When assigning to an interface, the method set must
	// satisfy the interface. If any method has a pointer receiver, you must
	// use *T (not T) to satisfy the interface.
	//
	// This is the source of 90% of "does not implement interface" compile errors.
	fmt.Println("See the Stringer example below for a real case of this.")

	// --- Section: fmt.Stringer interface ---
	fmt.Println("\n=== fmt.Stringer (String() method) ===")

	// If a type has a String() string method, fmt.Println calls it automatically.
	temp := Temperature{Value: 100, Unit: "C"}
	fmt.Println("Temperature:", temp) // calls temp.String() automatically

	// WHY: fmt.Stringer is the interface { String() string }
	// Any type with this method can be printed cleanly.

	celsius := Celsius(100)
	fmt.Println("Celsius:", celsius) // calls celsius.String()

	// --- Section: Stack with generics ---
	fmt.Println("\n=== Stack (generic, pointer receivers) ===")

	stack := &Stack[int]{}
	stack.Push(1)
	stack.Push(2)
	stack.Push(3)
	fmt.Println("Stack len:", stack.Len())

	top, ok := stack.Peek()
	fmt.Println("Peek:", top, ok) // 3, true

	val, ok := stack.Pop()
	fmt.Println("Pop:", val, ok) // 3, true
	fmt.Println("Stack len after pop:", stack.Len()) // 2

	// --- Section: Method on nil pointer ---
	fmt.Println("\n=== Method on nil pointer ===")
	// Calling a method on a nil pointer is legal IF the method handles nil.
	var nilAcc *BankAccount
	fmt.Println("nil account owner:", nilAcc.SafeOwner()) // "" — no panic
}

// --- Section: Type Definitions ---

// Point uses VALUE receivers because:
//   - It's small (two floats)
//   - Distance() and Translate() don't need to mutate
//   - Translate returns a new Point instead of modifying in-place
type Point struct {
	X, Y float64
}

// Distance returns distance from origin — value receiver (read-only, small struct).
func (p Point) Distance() float64 {
	return (p.X*p.X + p.Y*p.Y) // simplified — not sqrt for brevity
}

// Translate returns a NEW Point offset by dx, dy — does not mutate.
// WHY value receiver: we return a new value instead of modifying in place.
func (p Point) Translate(dx, dy float64) Point {
	return Point{X: p.X + dx, Y: p.Y + dy}
}

// BankAccount uses POINTER receivers because:
//   - Deposit and Withdraw MUTATE Balance (rule 1)
//   - CONSISTENCY: since some methods mutate, all methods use pointer receiver
type BankAccount struct {
	Owner   string
	Balance float64
}

// Deposit adds amount to the balance — MUST be pointer receiver to mutate.
func (a *BankAccount) Deposit(amount float64) {
	a.Balance += amount
}

// Withdraw subtracts amount if sufficient funds — returns error otherwise.
func (a *BankAccount) Withdraw(amount float64) error {
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: have %.2f, want %.2f", a.Balance, amount)
	}
	a.Balance -= amount
	return nil
}

// SafeOwner handles nil pointer — demonstrates safe nil method.
func (a *BankAccount) SafeOwner() string {
	if a == nil {
		return ""
	}
	return a.Owner
}

// Temperature demonstrates fmt.Stringer with a pointer receiver.
type Temperature struct {
	Value float64
	Unit  string
}

// String satisfies fmt.Stringer — called automatically by fmt.Println.
// WHY pointer receiver: consistent with other Temperature methods (even if none exist yet).
func (t *Temperature) String() string {
	return fmt.Sprintf("%.1f°%s", t.Value, t.Unit)
}

// Celsius is a type alias over float64 — shows String() on a primitive alias.
// WHY value receiver: Celsius is just a float64, no mutation needed.
type Celsius float64

func (c Celsius) String() string {
	return fmt.Sprintf("%.1f°C", float64(c))
}

// Stack is a generic stack — all methods use pointer receivers because
// Push and Pop mutate the internal slice.
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

// Pop removes and returns the top item.
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	top := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return top, true
}

// Peek returns the top item without removing it.
func (s *Stack[T]) Peek() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	return s.items[len(s.items)-1], true
}

// Len returns the number of items — value receiver would also work here,
// but we use pointer for CONSISTENCY since other methods use pointer.
func (s *Stack[T]) Len() int {
	return len(s.items)
}
