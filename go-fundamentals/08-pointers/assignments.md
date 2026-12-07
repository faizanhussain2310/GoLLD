# Assignments — Topic 08: Pointers

---

## Assignment 1: swap and Its Variants

**Spec:**
- Write `swapInts(a, b *int)` — swaps two integers
- Write `swapStrings(a, b *string)` — swaps two strings
- Write `swapGeneric[T any](a, b *T)` — generic swap (works for any type)
- Test all three in main and verify the values are actually swapped
- Add a comment explaining: why does swap need pointers and not just values?

**Skill practiced:** Basic pointer usage, why pointers are needed for mutation.

**Hint:** Without pointers, the function gets copies. `*a, *b = *b, *a` swaps the values at the addresses.

---

## Assignment 2: Slice Reallocation Trap

**Spec:**
- Write three functions:
  1. `setFirst(s []int, val int)` — sets `s[0] = val` (modifies element)
  2. `appendItem(s []int, val int)` — appends val to slice (won't propagate)
  3. `appendItemPtr(s *[]int, val int)` — appends via pointer (will propagate)
- In main:
  - Create `s := []int{10, 20, 30}`
  - Call `setFirst(s, 99)` — show s[0] changed
  - Call `appendItem(s, 99)` — show len(s) did NOT change
  - Call `appendItemPtr(&s, 99)` — show len(s) DID change
- Write comments explaining WHY each behaves the way it does

**Skill practiced:** Slice header semantics, when you need a pointer to a slice.

**Hint:** A slice is a struct internally: `{ptr *T, len int, cap int}`. When passed by value, the copy's len/cap changes don't affect the caller. But the ptr is the same, so element mutations are shared.

---

## Assignment 3: Linked List Operations

**Spec:**
- Define `Node` with `Val int` and `Next *Node`
- Implement:
  - `newList(vals ...int) *Node` — creates a linked list from values
  - `insertFront(head *Node, val int) *Node` — inserts at front, returns new head
  - `insertBack(head *Node, val int) *Node` — inserts at back, returns head
  - `deleteFirst(head *Node, val int) *Node` — deletes first node with matching val
  - `toSlice(head *Node) []int` — converts list to slice for easy printing
- Build a list `[1, 2, 3]`, insert 0 at front, insert 4 at back, delete 2, print the result

**Skill practiced:** Pointer-based data structures, returning updated pointers.

**Hint:** For `deleteFirst`, you may need a sentinel/dummy head node to handle deleting the actual head cleanly:
```go
dummy := &Node{Next: head}
// traverse using dummy.Next
return dummy.Next
```
