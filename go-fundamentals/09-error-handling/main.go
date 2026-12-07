// Topic 09: Error Handling — the Go way
//
// KEY CONCEPTS:
//   - error is just an interface: { Error() string }
//   - errors.New for simple errors
//   - fmt.Errorf with %w for wrapping (enables unwrapping chain)
//   - Custom error types with extra context
//   - errors.Is — checks identity through the unwrap chain
//   - errors.As — extracts concrete error type from the chain
//   - Sentinel errors: package-level var ErrXxx
//   - Panic/recover — for truly exceptional situations only
//   - Anti-patterns to avoid
//
// WHY GO HANDLES ERRORS THIS WAY:
//   In Java/Python, exceptions are thrown and propagate invisibly.
//   In Go, errors are RETURN VALUES — explicitly handled at every call site.
//   This makes error handling visible in the code, not hidden in stack traces.
//   The downside: more verbose. The upside: you always know what can fail.
//
// HOW TO RUN:
//   cd go-fundamentals && go run ./09-error-handling/
package main

import (
	"errors"
	"fmt"
)

// --- Section: Sentinel Errors ---
// Package-level sentinel errors — comparable with errors.Is
var (
	ErrNotFound      = errors.New("not found")
	ErrUnauthorized  = errors.New("unauthorized")
	ErrAlreadyExists = errors.New("already exists")
)

func main() {
	// --- Section: Basic Error Handling ---
	fmt.Println("=== Basic Error Handling ===")

	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("error:", err)
	} else {
		fmt.Println("10 / 2 =", result)
	}

	_, err = divide(10, 0)
	if err != nil {
		fmt.Println("divide by zero:", err)
	}

	// --- Section: Sentinel Errors + errors.Is ---
	fmt.Println("\n=== Sentinel Errors + errors.Is ===")

	user, err := findUser(1)
	if err != nil {
		// errors.Is traverses the unwrap chain to find ErrNotFound
		if errors.Is(err, ErrNotFound) {
			fmt.Println("user 1 not found — show 404 page")
		} else {
			fmt.Println("unexpected error:", err)
		}
	} else {
		fmt.Println("found user:", user)
	}

	// Wrapped error — errors.Is still finds it through the chain
	wrappedErr := fmt.Errorf("database layer: %w", ErrNotFound)
	fmt.Println("errors.Is through wrap:", errors.Is(wrappedErr, ErrNotFound)) // true

	// errors.Is vs == : always use errors.Is for wrapped errors
	fmt.Println("direct == comparison:", wrappedErr == ErrNotFound) // false — it's wrapped!

	// --- Section: Custom Error Types + errors.As ---
	fmt.Println("\n=== Custom Error Types + errors.As ===")

	err = validateUser(User{Name: "", Age: -5})
	if err != nil {
		var ve *ValidationError
		// errors.As extracts the concrete *ValidationError from the chain
		if errors.As(err, &ve) {
			fmt.Printf("Validation failed — field=%s, code=%d, msg=%s\n",
				ve.Field, ve.Code, ve.Message)
		}
	}

	// --- Section: Error Wrapping Chain ---
	fmt.Println("\n=== Error Wrapping Chain ===")

	err = callChain()
	fmt.Println("final error:", err)

	// Unwrap the chain manually
	fmt.Println("\nUnwrapping manually:")
	for err != nil {
		fmt.Println(" →", err)
		err = errors.Unwrap(err)
	}

	// --- Section: Multiple Error Types ---
	fmt.Println("\n=== Multiple Errors in one Call ===")

	// Sometimes you want to return all validation errors, not just the first.
	err = validateForm(FormData{Name: "", Email: "not-an-email", Age: -1})
	if err != nil {
		var me *MultiError
		if errors.As(err, &me) {
			fmt.Println("form validation errors:")
			for _, e := range me.Errors {
				fmt.Println(" -", e)
			}
		}
	}

	// --- Section: Panic and Recover ---
	fmt.Println("\n=== Panic and Recover ===")

	// panic should only be used for truly unrecoverable situations:
	//   - programming errors (index out of bounds, nil dereference)
	//   - critical invariant violations during startup
	// NEVER use panic for expected errors (user not found, bad input, etc.)

	err = safeRun(func() {
		mustDivide(10, 2) // normal
	})
	fmt.Println("safeRun normal:", err)

	err = safeRun(func() {
		mustDivide(10, 0) // panics
	})
	fmt.Println("safeRun panic:", err)

	// --- Section: Anti-patterns ---
	fmt.Println("\n=== Anti-patterns to AVOID ===")
	fmt.Println("1. Swallowing errors:   result, _ := riskyOp()  ← only OK if you truly don't care")
	fmt.Println("2. Panicking for logic: if !found { panic(...) } ← return error instead")
	fmt.Println("3. fmt.Println(err) and continue ← log it or return it, not both (usually)")
	fmt.Println("4. Wrapping without context: fmt.Errorf(\"%w\", err) ← add context: \"opening file: %w\"")
}

// --- Section: Type Definitions ---

// User is a simple domain entity.
type User struct {
	ID   int
	Name string
	Age  int
}

// ValidationError carries structured error context.
type ValidationError struct {
	Field   string
	Message string
	Code    int
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error [%d] on %s: %s", e.Code, e.Field, e.Message)
}

// MultiError holds multiple errors — useful for form validation.
type MultiError struct {
	Errors []error
}

func (m *MultiError) Error() string {
	return fmt.Sprintf("%d validation errors", len(m.Errors))
}

// FormData is input to be validated.
type FormData struct {
	Name  string
	Email string
	Age   int
}

// --- Section: Functions ---

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// findUser simulates a database lookup with sentinel error.
// WHY %w: wrapping preserves the original error for errors.Is/errors.As callers.
func findUser(id int) (*User, error) {
	users := map[int]*User{
		2: {ID: 2, Name: "Alice", Age: 30},
	}
	u, ok := users[id]
	if !ok {
		// Wrap ErrNotFound with context — callers can still detect it via errors.Is
		return nil, fmt.Errorf("findUser(%d): %w", id, ErrNotFound)
	}
	return u, nil
}

// validateUser returns a structured error with field context.
func validateUser(u User) error {
	if u.Name == "" {
		return fmt.Errorf("validateUser: %w",
			&ValidationError{Field: "name", Message: "cannot be empty", Code: 400})
	}
	if u.Age < 0 {
		return fmt.Errorf("validateUser: %w",
			&ValidationError{Field: "age", Message: "cannot be negative", Code: 400})
	}
	return nil
}

// callChain shows wrapping across call layers.
func callChain() error {
	return layer3()
}

func layer3() error {
	return fmt.Errorf("layer3: %w", layer2())
}

func layer2() error {
	return fmt.Errorf("layer2: %w", layer1())
}

func layer1() error {
	return ErrNotFound
}

// validateForm collects all validation errors.
func validateForm(f FormData) error {
	var errs []error

	if f.Name == "" {
		errs = append(errs, &ValidationError{Field: "name", Message: "required", Code: 400})
	}
	if len(f.Email) == 0 || f.Email[0] == '@' {
		errs = append(errs, &ValidationError{Field: "email", Message: "invalid format", Code: 400})
	}
	if f.Age < 0 {
		errs = append(errs, &ValidationError{Field: "age", Message: "must be >= 0", Code: 400})
	}

	if len(errs) > 0 {
		return &MultiError{Errors: errs}
	}
	return nil
}

// mustDivide panics on zero — for use in situations where zero is a programming error.
// WHY: Some operations are "must succeed or something is fundamentally wrong."
// Example: loading a required config file at startup.
func mustDivide(a, b float64) float64 {
	if b == 0 {
		panic(fmt.Sprintf("mustDivide: cannot divide %.2f by zero", a))
	}
	return a / b
}

// safeRun wraps a function that may panic, converting panics to error values.
// WHY: Useful at system boundaries (HTTP handlers, goroutine launchers)
// to prevent a single panic from crashing the whole server.
func safeRun(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered from panic: %v", r)
		}
	}()
	fn()
	return nil
}
