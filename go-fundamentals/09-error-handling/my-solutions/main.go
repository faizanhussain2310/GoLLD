package main

import (
	"fmt"
	"errors"
	"regexp"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrAlreadyExists = errors.New("user already exists")
)

func main() {
	user := &User{id: 1, name: "", email: ""}
	store := &UserStore{users: make(map[int]*User)}
	
	store.AddUser(user)
	val, err := store.Get(user)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(val)
	err = store.Delete(user.id)
	if err != nil {
		fmt.Println(err)
	}
	val, err = store.Get(user)
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			fmt.Println("User Not Found")
		}
	}
	fmt.Println(val)
	
	err = ValidatePassword("abc")
	if err != nil {
		var ve *ValidationError
		if errors.As(err, &ve) {
			fmt.Printf("Validation Error: %s (rule: %s)\n", ve.Message, ve.Rule)
		}
	}
	
	err = ValidatePassword("password")
	if err != nil {
		var ve *ValidationError
		if errors.As(err, &ve) {
			fmt.Printf("Validation Error: %s (rule: %s)\n", ve.Message, ve.Rule)
		}
	}
	
	err = ValidatePassword("password123")
	if err != nil {
		var ve *ValidationError
		if errors.As(err, &ve) {
			fmt.Printf("Validation Error: %s (rule: %s)\n", ve.Message, ve.Rule)
		}
	}
	
	result, err := SafeDivide(10, 2)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(result)
	
	result, err = SafeDivide(10, 0)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(result)
}

type User struct {
	id int
	name string
	email string
}

type UserStore struct {
	users map[int]*User
}

func (u *UserStore) AddUser(user *User) (error) {
	if _, exists := u.users[user.id]; exists {
		return fmt.Errorf("User Already Exists: %w", ErrAlreadyExists)
	}
	
	u.users[user.id] = user
	return nil
}

func (u *UserStore) Get(user *User) (*User, error) {
	if u, exists := u.users[user.id]; exists {
		return u, nil
	}
	return nil, fmt.Errorf("User Not Exist: %w", ErrUserNotFound)
}

func (u *UserStore) Delete(id int) (error) {
	if _, exists := u.users[id]; exists {
		delete(u.users, id)
		return nil
	}
	return fmt.Errorf("User Not Exist: %w", ErrUserNotFound)
}

type ValidationError struct {
	Field string
	Rule string
	Message string
}

func (v *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", v.Field, v.Message)
}

func ValidatePassword(password string) error {
	if len(password) < 8 {
		return &ValidationError{Field: "password", Rule: "min_length", Message: "password must be at least 8 characters"}
	}
	
	//does not contain any digits
	if !regexp.MustCompile(`\d`).MatchString(password) {
		return &ValidationError{Field: "password", Rule: "no_digits", Message: "password must contain at least one digit"}
	}
	
	if password == "password" || password == "12345678" {
		return &ValidationError{Field: "password", Rule: "common_password", Message: "password is too common"}
	}
		
	return nil
}

func MustDivide(a, b float64) (float64) {
	if b == 0 {
		panic("division by zero")
	}
	return a/b
}

func SafeDivide(a, b float64) (result float64, err error) {
	defer func() {
		if r := recover(); r != nil {
			result = 0.0
			err = fmt.Errorf("recovered from panic: %v", r)
		}
	}()
	
	result = MustDivide(a, b)
	return result, nil
}

func SafeDivideGeneric[T any](fn func() T) (result T, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered from panic: %v", r)
		}
	}()
	
	result = fn()
	return result, nil
}