package main

import "sync/atomic"

type User struct {
	UserId   int64
	Name     string
	Email    string
}

var userCounter int64

func NewUser(name, email string) *User {
	userId := atomic.AddInt64(&userCounter, 1)
	return &User{
		UserId: userId,
		Name:   name,
		Email:  email,
	}
}