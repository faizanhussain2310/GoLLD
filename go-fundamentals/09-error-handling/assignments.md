# Assignments — Topic 09: Error Handling

---

## Assignment 1: UserStore with Sentinel Error

**Spec:**
- Define `var ErrUserNotFound = errors.New("user not found")`
- Define `User` struct with `ID int`, `Name string`, `Email string`
- Implement `UserStore` struct with an in-memory `map[int]*User`
- Methods:
  - `Add(u User) error` — returns `ErrAlreadyExists` if ID exists
  - `Get(id int) (*User, error)` — returns wrapped `ErrUserNotFound` if missing
  - `Delete(id int) error` — returns wrapped `ErrUserNotFound` if missing
- In main:
  - Add a user, get them, delete them, try to get them again
  - Use `errors.Is(err, ErrUserNotFound)` to detect the "not found" case

**Skill practiced:** Sentinel errors, wrapping with `%w`, `errors.Is`.

**Hint:** `fmt.Errorf("Get(%d): %w", id, ErrUserNotFound)` wraps the sentinel. `errors.Is` unwraps it.

---

## Assignment 2: ValidationError with errors.As

**Spec:**
- Define `ValidationError` struct with `Field string`, `Rule string`, `Message string`
- Implement `Error() string`
- Write `validatePassword(password string) error` that checks:
  - Length >= 8 → `ValidationError{Field: "password", Rule: "min_length", ...}`
  - Contains at least one digit → `ValidationError{Field: "password", Rule: "require_digit", ...}`
  - Not equal to "password" or "123456" → `ValidationError{Field: "password", Rule: "common_password", ...}`
- In main, test with "abc", "password", "hello123", "Secur3pass"
- Use `errors.As(err, &ve)` to extract and print the ValidationError fields

**Skill practiced:** Custom error types, `errors.As`, returning structured errors.

**Hint:** Return the first failing rule only. Wrap the ValidationError: `fmt.Errorf("validatePassword: %w", &ve)`.

---

## Assignment 3: safeDiv with panic → error

**Spec:**
- Write `mustDivide(a, b float64) float64` that panics if `b == 0`
- Write `safeDivide(a, b float64) (result float64, err error)` that:
  - Uses `defer` + `recover` to convert a panic into an error
  - Returns the result normally if no panic
- Test with: `safeDivide(10, 2)` → should return (5, nil)
- Test with: `safeDivide(10, 0)` → should return (0, error("..."))
- Bonus: Make `safeDivide` a generic wrapper: `safeCall[T any](fn func() T) (T, error)`
  that runs any function and converts panics to errors

**Skill practiced:** panic, recover, defer, named return values.

**Hint:**
```go
func safeDivide(a, b float64) (result float64, err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("panic: %v", r)
        }
    }()
    result = mustDivide(a, b)
    return
}
```
Named return `result` can be set inside the function body and returned via naked return.
