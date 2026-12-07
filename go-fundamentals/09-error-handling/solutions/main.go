// Solutions: Topic 09 — Error Handling
// Run: cd go-fundamentals && go run ./09-error-handling/solutions/
package main

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

// --- Solution 1: UserStore with sentinel error ---

var ErrUserNotFound = errors.New("user not found")
var ErrAlreadyExists = errors.New("already exists")

type User struct {
	ID    int
	Name  string
	Email string
}

type UserStore struct {
	mu    sync.RWMutex
	users map[int]User
}

func NewUserStore() *UserStore {
	return &UserStore{users: make(map[int]User)}
}

func (s *UserStore) Add(u User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.users[u.ID]; exists {
		return fmt.Errorf("Add(%d): %w", u.ID, ErrAlreadyExists)
	}
	s.users[u.ID] = u
	return nil
}

func (s *UserStore) Get(id int) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	if !ok {
		return User{}, fmt.Errorf("Get(%d): %w", id, ErrUserNotFound)
	}
	return u, nil
}

func (s *UserStore) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[id]; !ok {
		return fmt.Errorf("Delete(%d): %w", id, ErrUserNotFound)
	}
	delete(s.users, id)
	return nil
}

// --- Solution 2: ValidationError + errors.As ---

type ValidationError struct {
	Field   string
	Rule    string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation[%s.%s]: %s", e.Field, e.Rule, e.Message)
}

func validatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("validatePassword: %w", &ValidationError{
			Field:   "password",
			Rule:    "min_length",
			Message: "must be at least 8 characters",
		})
	}
	hasDigit := false
	for _, ch := range password {
		if ch >= '0' && ch <= '9' {
			hasDigit = true
			break
		}
	}
	if !hasDigit {
		return fmt.Errorf("validatePassword: %w", &ValidationError{
			Field:   "password",
			Rule:    "require_digit",
			Message: "must contain at least one digit",
		})
	}
	common := []string{"password", "123456", "qwerty"}
	for _, c := range common {
		if strings.EqualFold(password, c) {
			return fmt.Errorf("validatePassword: %w", &ValidationError{
				Field:   "password",
				Rule:    "common_password",
				Message: "password is too common",
			})
		}
	}
	return nil
}

// --- Solution 3: safeDivide with panic → error ---

func mustDivide(a, b float64) float64 {
	if b == 0 {
		panic(fmt.Sprintf("mustDivide: cannot divide %.2f by zero", a))
	}
	return a / b
}

func safeDivide(a, b float64) (result float64, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	result = mustDivide(a, b)
	return
}

func main() {
	// Solution 1
	fmt.Println("=== Solution 1: UserStore ===")
	store := NewUserStore()

	store.Add(User{ID: 1, Name: "Alice", Email: "alice@example.com"})

	u, err := store.Get(1)
	fmt.Println("Get(1):", u.Name, err)

	err = store.Delete(1)
	fmt.Println("Delete(1):", err)

	_, err = store.Get(1)
	if errors.Is(err, ErrUserNotFound) {
		fmt.Println("Get(1) after delete → ErrUserNotFound detected via errors.Is")
	}

	err = store.Add(User{ID: 2, Name: "Bob"})
	err = store.Add(User{ID: 2, Name: "Bob"}) // duplicate
	if errors.Is(err, ErrAlreadyExists) {
		fmt.Println("duplicate Add → ErrAlreadyExists detected")
	}

	// Solution 2
	fmt.Println("\n=== Solution 2: validatePassword ===")
	passwords := []string{"abc", "password", "hello123", "Secur3pass"}
	for _, p := range passwords {
		err := validatePassword(p)
		if err != nil {
			var ve *ValidationError
			if errors.As(err, &ve) {
				fmt.Printf("  %q → field=%s rule=%s msg=%s\n", p, ve.Field, ve.Rule, ve.Message)
			}
		} else {
			fmt.Printf("  %q → valid\n", p)
		}
	}

	// Solution 3
	fmt.Println("\n=== Solution 3: safeDivide ===")
	r, err := safeDivide(10, 2)
	fmt.Printf("safeDivide(10,2) → %.2f, %v\n", r, err)

	r, err = safeDivide(10, 0)
	fmt.Printf("safeDivide(10,0) → %.2f, %v\n", r, err)
}
