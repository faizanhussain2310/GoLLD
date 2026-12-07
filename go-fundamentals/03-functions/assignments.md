# Assignments — Topic 03: Functions

---

## Assignment 1: divide with Custom Error

**Spec:**
- Write `divide(a, b float64) (float64, error)`
- Return a descriptive error when `b == 0`
- Call it three times: `divide(10, 2)`, `divide(7, 0)`, `divide(0, 5)`
- Handle the error at each call site and print either the result or the error

**Skill practiced:** Multiple return values, `(result, error)` pattern, error handling at call site.

**Hint:** Use `fmt.Errorf("cannot divide %.2f by zero", b)` for a descriptive error message.

---

## Assignment 2: Memoize Closure

**Spec:**
- Write `memoize(fn func(int) int) func(int) int`
- It returns a new function that caches results of `fn`
- If the same input is called again, return the cached result without calling `fn`
- Prove it works by adding a `fmt.Println("computing...")` inside the original `fn`
  and verifying it prints only once per unique input

Example:
```go
expensiveFn := func(n int) int {
    fmt.Println("computing for", n)
    return n * n
}
memoized := memoize(expensiveFn)
fmt.Println(memoized(5))  // prints "computing for 5" then 25
fmt.Println(memoized(5))  // prints only 25 (cached)
fmt.Println(memoized(6))  // prints "computing for 6" then 36
```

**Skill practiced:** Closures capturing a map, factory functions.

**Hint:** The cache is a `map[int]int` declared inside `memoize`. The returned function closes over it.

---

## Assignment 3: defer + recover for Safe Execution

**Spec:**
- Write `safeRun(fn func()) (err error)`
  - It runs `fn()` inside a deferred recover
  - If `fn` panics, `safeRun` should return an error with the panic message instead of crashing
  - If `fn` runs normally, return nil
- Test it with:
  - A function that panics: `func() { panic("something went wrong") }`
  - A normal function: `func() { fmt.Println("all good") }`

**Skill practiced:** defer, recover, converting panics to errors.

**Hint:**
```go
func safeRun(fn func()) (err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("recovered from panic: %v", r)
        }
    }()
    fn()
    return nil
}
```
Note: `err` is a named return — the deferred function can assign to it.
