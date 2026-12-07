package main

import "errors"

var (
	ErrUserNotFound = errors.New("user not found")
	ErrGroupNotFound = errors.New("group not found")
	ErrExpenseNotFound = errors.New("expense not found")
	ErrUserAlreadyInGroup = errors.New("user already in group")
	ErrUserNotFoundInGroup = errors.New("user not found in group")
	ErrInvalidSplit = errors.New("split amounts do not sum to expense amount")
)