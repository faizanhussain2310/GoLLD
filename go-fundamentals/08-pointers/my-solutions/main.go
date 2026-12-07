package main

import (
	"fmt"
)

func main() {
	// swap need pointer because with pointer, we will be passing the copy of the values
	// but we want to modify the original values, so we need to pass the address of the variables
	
	a, b := 1, 2
	fmt.Printf("Before Swap, a=%d, b=%d\n", a, b)
	swapInts(&a, &b)
	fmt.Printf("After Swap, a=%d, b=%d\n", a, b)

	s1, s2 := "hello", "world"
	fmt.Printf("Before Swap, s1=%s, s2=%s\n", s1, s2)
	swapStrings(&s1, &s2)
	fmt.Printf("After Swap, s1=%s, s2=%s\n", s1, s2)

	g1, g2 := 1.5, 2.5
	fmt.Printf("Before Swap, g1=%f, g2=%f\n", g1, g2)
	swapGeneric(&g1, &g2)
	fmt.Printf("After Swap, g1=%f, g2=%f\n", g1, g2)
	
	s := []int{1, 2, 3, 4}
	fmt.Println("Array At The Begiining: ", s)
	setFirst(s, 100)
	fmt.Println("Array After setFirst: ", s)
	
	//No Change On Append
	appendItem(s, 5)
	fmt.Println("Array After appendItem: ", s)
	
	//Changes On AppendPtr
	appendItemPtr(&s, 5)
	fmt.Println("Array After appendItemPtr: ", s)
	
	head := &Node{Val: 1, Next: nil}
	head = insertFront(head, 2)
	head = insertFront(head, 3)
	fmt.Println("Linked List After insertFront: ", toSlice(head))
	
	head = insertBack(head, 4)
	head = insertBack(head, 5)
	fmt.Println("Linked List After insertBack: ", toSlice(head))
	
	head = deleteFirst(head, 3)
	fmt.Println("Linked List After deleteFirst: ", toSlice(head))	
	
}

func swapInts(a, b *int) {
	*a, *b = *b, *a
}

func swapStrings(a, b *string) {
	*a, *b = *b, *a
}

func swapGeneric[T any](a, b *T) {
	*a, *b = *b, *a
}

func setFirst(s []int, num int) {
	s[0] = num
}

func appendItem(s []int, num int) {
	s = append(s, num)
}

func appendItemPtr(s *[]int, num int) {
	*s = append(*s, num)
}

type Node struct {
	Val int
	Next *Node
}

func newList(num ...int) *Node {
	head := &Node {
		Val: num[0],
		Next: nil,
	}
	
	current := head
	
	for _, n := range num[1:] {
		current.Next = &Node {
			Val: n,
			Next: nil,
		}
		
		current = current.Next
	}
	
	return head
}

func insertFront(head *Node, num int) *Node {
	newHead := &Node {
		Val: num,
		Next: head,
	}
	return newHead
}

func insertBack(head *Node, num int) *Node {
	current := head
	
	for current.Next != nil {
		current = current.Next
	}
	
	current.Next = &Node {
		Val: num,
		Next: nil,
	}
	
	return head
}

func deleteFirst(head *Node, num int) *Node {
	if head == nil {
		return nil
	}
	
	current := head
	
	if current.Val == num {
		return current.Next
	}
	
	for current.Next != nil {
		if current.Next.Val == num {
			current.Next = current.Next.Next
			return head
		}
		current = current.Next
	}
	
	return head
}

func toSlice(head *Node) []int {
	array := []int{}
	
	current := head
	
	for current.Next != nil {
		array = append(array, current.Val)
		current = current.Next
	}
	
	array = append(array, current.Val)
	return array
}