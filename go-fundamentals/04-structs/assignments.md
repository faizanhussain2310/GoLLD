# Assignments — Topic 04: Structs

---

## Assignment 1: BankAccount Copy Semantics

**Spec:**
- Define a `BankAccount` struct with `Owner string` and `Balance float64`
- Write `addInterest(account BankAccount, rate float64)` that multiplies `Balance` by `(1 + rate)`
- Call it and print the balance before and after — demonstrate that the balance in `main` does NOT change
- Write a comment explaining why the balance doesn't change and what you'd need to change to make it work

**Skill practiced:** Value type semantics — structs are copied on assignment and function calls.

**Hint:** Look at `addInterestByValue` in `main.go`. The original is unchanged because the function gets a copy.

---

## Assignment 2: Rectangle with Area and Perimeter

**Spec:**
- Define a `Point` struct with `X, Y float64`
- Define a `Rectangle` struct with two `Point` fields: `TopLeft` and `BottomRight`
- Write `area(r Rectangle) float64` and `perimeter(r Rectangle) float64`
- Create a rectangle from `(0, 0)` to `(5, 3)` and print area and perimeter
- Bonus: Add a `contains(r Rectangle, p Point) bool` that returns true if the point is inside the rectangle

**Skill practiced:** Nested structs, named field initialization, working with value types.

**Hint:** Area = width × height. Width = |BottomRight.X - TopLeft.X|. Height = |BottomRight.Y - TopLeft.Y|.

---

## Assignment 3: Anonymous Struct for Config

**Spec:**
- Write a function `loadConfig() struct { Host string; Port int; TLS bool; MaxConn int }`
  that returns an anonymous struct with hard-coded values (or from some constants)
- Call it in main and print each field individually
- Write a test table using a slice of anonymous structs to test a `validatePort(port int) bool` function:
  - Port 80 → valid
  - Port 0 → invalid  
  - Port 65535 → valid
  - Port 65536 → invalid

**Skill practiced:** Anonymous structs, table-driven test patterns (used in all Go testing).

**Hint:**
```go
tests := []struct {
    port  int
    valid bool
}{
    {80, true},
    {0, false},
    ...
}
```
