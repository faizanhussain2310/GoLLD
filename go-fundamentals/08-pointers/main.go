// Topic 08: Pointers — pass by value vs pass by reference
//
// KEY CONCEPTS:
//   - & (address-of) and * (dereference)
//   - Go passes EVERYTHING by value — pointers included
//   - Slices and maps already contain internal pointers
//   - When to use explicit pointers in LLD
//   - new(T) vs &T{} — prefer &T{}
//   - No pointer arithmetic in Go
//
// THE MOST COMMON CONFUSION:
//   "Slices are reference types" — this is imprecise.
//   A slice is a 3-word header: (pointer to array, length, capacity).
//   When you pass a slice to a function, you pass a COPY of this header.
//   The copy points to the SAME underlying array.
//   So: modifying elements works. But append() may create a new array,
//   and the caller doesn't see the new slice header — only the new elements
//   in the ORIGINAL array (if capacity allowed) or nothing (if reallocated).
//
// HOW TO RUN:
//   cd go-fundamentals && go run ./08-pointers/
package main

import "fmt"

func main() {
	// --- Section: Basic Pointer Operations ---
	fmt.Println("=== Basic Pointer Operations ===")

	x := 42
	p := &x           // p holds the ADDRESS of x
	fmt.Println("x =", x)
	fmt.Println("&x (address) =", p)
	fmt.Println("*p (dereference) =", *p) // reads the value at the address

	*p = 100 // modifies x through the pointer
	fmt.Println("After *p = 100, x =", x) // x is now 100

	// --- Section: Pointer to Struct ---
	fmt.Println("\n=== Pointer to Struct ===")

	// &T{} is the idiomatic Go constructor pattern.
	// It allocates a struct and returns a pointer to it.
	user := &User{Name: "Alice", Age: 30}
	fmt.Println("user:", user)
	fmt.Println("user.Name:", user.Name) // Go auto-dereferences: (*user).Name

	// new(T) also works but is less common for structs
	user2 := new(User)
	user2.Name = "Bob"
	fmt.Println("user2:", user2)

	// --- Section: Swap — classic pointer example ---
	fmt.Println("\n=== Swap via Pointers ===")

	a, b := 10, 20
	fmt.Println("before swap: a =", a, "b =", b)
	swap(&a, &b)
	fmt.Println("after swap:  a =", a, "b =", b)

	// --- Section: Slice Header Semantics ---
	fmt.Println("\n=== Slice Header Semantics ===")

	// Case 1: modifying elements works (shared underlying array)
	s := []int{1, 2, 3, 4, 5}
	fmt.Println("before double:", s)
	doubleElements(s) // modifies elements in-place via shared array
	fmt.Println("after doubleElements:", s) // [2 4 6 8 10] — changed!

	// Case 2: append within capacity — also reflected in caller
	// (only if the slice has spare capacity)

	// Case 3: append triggers reallocation — NOT reflected in caller
	s2 := []int{1, 2, 3}
	fmt.Println("\nbefore appendElement:", s2)
	appendElement(s2, 99) // s2 in main is NOT modified
	fmt.Println("after appendElement:", s2) // still [1 2 3] — caller unchanged!

	// To propagate a new slice: either return it or pass *[]int
	s3 := appendAndReturn(s2, 99) // receive the new slice
	fmt.Println("appendAndReturn result:", s3)

	// --- Section: Map reference semantics ---
	fmt.Println("\n=== Map Reference Semantics ===")

	// A map variable is already a pointer to a hash table.
	// Passing a map "by value" still shares the underlying data.
	m := map[string]int{"a": 1}
	addToMap(m, "b", 2)
	fmt.Println("map after addToMap:", m) // has "b" — shared!

	// But reassigning the map variable itself doesn't propagate:
	replaceMap(m) // replaces the local copy of the pointer
	fmt.Println("map after replaceMap:", m) // still original map

	// --- Section: Pointer as sentinel nil ---
	fmt.Println("\n=== Pointer as nil Sentinel ===")

	// Sometimes nil is a meaningful return value — "not found"
	found := findUser([]User{{Name: "Alice", Age: 30}}, "Alice")
	if found != nil {
		fmt.Println("found:", found.Name)
	}

	notFound := findUser([]User{{Name: "Alice", Age: 30}}, "Bob")
	if notFound == nil {
		fmt.Println("Bob not found — nil pointer used as sentinel")
	}

	// --- Section: When to use pointers (LLD decision guide) ---
	fmt.Println("\n=== Pointer Decision Guide ===")
	fmt.Println("Use pointer receiver/argument when:")
	fmt.Println("  1. You need to MUTATE the struct (Deposit, Withdraw, Set, Update)")
	fmt.Println("  2. The struct is LARGE (avoids expensive copy)")
	fmt.Println("  3. Struct contains sync.Mutex or sync.WaitGroup (ALWAYS pointer)")
	fmt.Println("  4. nil is a meaningful sentinel value (not found, optional)")
	fmt.Println("  5. You need pointer receiver methods to satisfy an interface")
	fmt.Println()
	fmt.Println("Use value when:")
	fmt.Println("  1. Small struct, read-only (Point, Color, UUID)")
	fmt.Println("  2. You WANT copy semantics (immutable value types)")

	// --- Section: Linked list with *Node ---
	fmt.Println("\n=== Linked List ===")

	head := buildList([]int{1, 2, 3, 4, 5})
	fmt.Print("list: ")
	printList(head)
	fmt.Println()

	head = insertFront(head, 0)
	fmt.Print("after insertFront(0): ")
	printList(head)
	fmt.Println()
}

// --- Section: Type Definitions and Functions ---

// User is a typical struct used in LLD (User entity).
type User struct {
	Name string
	Age  int
}

func (u *User) String() string {
	return fmt.Sprintf("User{%s, %d}", u.Name, u.Age)
}

// swap swaps two integers using pointers.
func swap(a, b *int) {
	*a, *b = *b, *a
}

// doubleElements modifies elements via the shared underlying array.
// The slice header (pointer/len/cap) is passed by value, but the elements
// live in the array the pointer points to — shared between caller and callee.
func doubleElements(s []int) {
	for i := range s {
		s[i] *= 2
	}
}

// appendElement appends to the LOCAL copy of the slice header.
// The caller's slice is NOT modified when reallocation occurs.
func appendElement(s []int, v int) {
	s = append(s, v) // s is a local copy — caller doesn't see this
	_ = s
}

// appendAndReturn is the correct pattern: return the new slice.
func appendAndReturn(s []int, v int) []int {
	return append(s, v)
}

// addToMap works because the map variable holds a pointer to a hash table.
// Both the caller and callee share the same underlying hash table.
func addToMap(m map[string]int, key string, val int) {
	m[key] = val // modifies the shared hash table
}

// replaceMap tries to replace the whole map — doesn't affect caller.
func replaceMap(m map[string]int) {
	m = map[string]int{"x": 999} // replaces local copy of the pointer
	_ = m
}

// findUser returns a *User pointer — nil means "not found".
// WHY pointer: nil is a valid "not found" sentinel.
func findUser(users []User, name string) *User {
	for i := range users {
		if users[i].Name == name {
			return &users[i]
		}
	}
	return nil
}

// Node is a linked list node — uses a pointer to the next node.
type Node struct {
	Val  int
	Next *Node
}

func buildList(vals []int) *Node {
	if len(vals) == 0 {
		return nil
	}
	head := &Node{Val: vals[0]}
	curr := head
	for _, v := range vals[1:] {
		curr.Next = &Node{Val: v}
		curr = curr.Next
	}
	return head
}

func insertFront(head *Node, val int) *Node {
	return &Node{Val: val, Next: head}
}

func printList(head *Node) {
	for curr := head; curr != nil; curr = curr.Next {
		if curr.Next != nil {
			fmt.Printf("%d → ", curr.Val)
		} else {
			fmt.Printf("%d", curr.Val)
		}
	}
}
