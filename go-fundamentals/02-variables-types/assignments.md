# Assignments — Topic 02: Variables, Types, Zero Values, Constants

---

## Assignment 1: All Declaration Forms

**Spec:**
- Write a `main()` that declares 5 variables using every form:
  1. `var` with explicit type
  2. `var` with inferred type
  3. Short declaration `:=`
  4. A `var` block (at least 3 variables)
  5. A package-level `var`
- Print the zero value of each before assigning any value to it (declare first, print zero, then assign)
- Also declare a `const` block with at least 3 related constants

**Skill practiced:** Knowing which declaration form to use and when `:=` is not available (package level).

**Hint:** To print zero values, declare with `var` but don't assign. Try declaring a `var` with `:=` at package level and observe the compiler error.

---

## Assignment 2: Custom Enum Type with `String()`

**Spec:**
- Create a `DayType` based on `int` with these values using `iota`:
  `Weekday`, `Weekend`, `Holiday`
- Add a `String() string` method that returns human-readable names
- Write a function `classify(d int) DayType` that returns `Weekday` for 1-5, `Weekend` for 6-7, `Holiday` for 0
- Print all 3 DayType values — they should print their names, not numbers

**Skill practiced:** `iota`, type definitions, adding methods to custom types, `fmt.Stringer`.

**Hint:** Look at the `Status` type in `main.go`. The `String()` method is called automatically by `fmt.Println`.

---

## Assignment 3: Nil Map Panic and Recovery

**Spec:**
- Declare a `nil` map (`var m map[string]int`)
- Prove that **reading** from it is safe (print the zero value for a missing key)
- Prove that **writing** to it panics — use `recover()` inside a deferred function to catch the panic and print `"caught panic: <message>"`
- Then initialize the map with `make` and show the write succeeds

**Skill practiced:** Nil vs initialized maps, defer+recover for panic handling.

**Hint:**
```go
defer func() {
    if r := recover(); r != nil {
        fmt.Println("caught panic:", r)
    }
}()
```
This deferred function runs if the enclosing function panics.
