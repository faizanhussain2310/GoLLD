// Solutions: Topic 08 — Pointers
// Run: cd go-fundamentals && go run ./08-pointers/solutions/
package main

import "fmt"

// --- Solution 1: swap variants ---

func swapInts(a, b *int) {
	*a, *b = *b, *a
}

func swapStrings(a, b *string) {
	*a, *b = *b, *a
}

func swapGeneric[T any](a, b *T) {
	*a, *b = *b, *a
}

// --- Solution 2: Slice reallocation trap ---

// setFirst modifies an element — shared underlying array, change IS visible.
func setFirst(s []int, val int) {
	if len(s) > 0 {
		s[0] = val
	}
}

// appendItem appends to a LOCAL copy of the slice header — NOT visible to caller.
func appendItem(s []int, val int) {
	s = append(s, val) // local reassignment; caller's header unchanged
	_ = s
}

// appendItemPtr appends via pointer — caller's header IS updated.
func appendItemPtr(s *[]int, val int) {
	*s = append(*s, val)
}

// --- Solution 3: Linked list ---

type Node struct {
	Val  int
	Next *Node
}

func newList(vals ...int) *Node {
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

func insertBack(head *Node, val int) *Node {
	newNode := &Node{Val: val}
	if head == nil {
		return newNode
	}
	curr := head
	for curr.Next != nil {
		curr = curr.Next
	}
	curr.Next = newNode
	return head
}

// deleteFirst uses a dummy head to handle deleting the actual head cleanly.
func deleteFirst(head *Node, val int) *Node {
	dummy := &Node{Next: head}
	curr := dummy
	for curr.Next != nil {
		if curr.Next.Val == val {
			curr.Next = curr.Next.Next // skip the node
			break
		}
		curr = curr.Next
	}
	return dummy.Next
}

func toSlice(head *Node) []int {
	var result []int
	for curr := head; curr != nil; curr = curr.Next {
		result = append(result, curr.Val)
	}
	return result
}

func main() {
	// Solution 1
	fmt.Println("=== Solution 1: swap ===")
	a, b := 10, 20
	swapInts(&a, &b)
	fmt.Println("swapInts:", a, b) // 20 10

	s1, s2 := "hello", "world"
	swapStrings(&s1, &s2)
	fmt.Println("swapStrings:", s1, s2) // world hello

	x, y := 3.14, 2.71
	swapGeneric(&x, &y)
	fmt.Println("swapGeneric:", x, y) // 2.71 3.14

	// Solution 2
	fmt.Println("\n=== Solution 2: slice reallocation ===")
	s := []int{10, 20, 30}

	setFirst(s, 99)
	fmt.Println("after setFirst(99):", s) // [99 20 30] — changed!

	appendItem(s, 99)
	fmt.Println("after appendItem(99):", s) // [99 20 30] — unchanged! (len still 3)

	appendItemPtr(&s, 99)
	fmt.Println("after appendItemPtr(99):", s) // [99 20 30 99] — changed!

	// Solution 3
	fmt.Println("\n=== Solution 3: Linked list ===")
	head := newList(1, 2, 3)
	fmt.Println("initial:", toSlice(head))      // [1 2 3]

	head = insertFront(head, 0)
	fmt.Println("insertFront(0):", toSlice(head)) // [0 1 2 3]

	head = insertBack(head, 4)
	fmt.Println("insertBack(4):", toSlice(head))  // [0 1 2 3 4]

	head = deleteFirst(head, 2)
	fmt.Println("deleteFirst(2):", toSlice(head)) // [0 1 3 4]

	head = deleteFirst(head, 0) // delete actual head
	fmt.Println("deleteFirst(0):", toSlice(head)) // [1 3 4]
}
