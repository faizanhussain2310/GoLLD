package main

import (
	"sync"
	"sync/atomic"
)

var userIDCounter int64

type User struct {
	id      int64
	name    string
	contact string
}

func NewUser(name, contact string) *User {
	id := atomic.AddInt64(&userIDCounter, 1)
	return &User{
		id:      id,
		name:    name,
		contact: contact,
	}
}

type UserManager struct {
	users map[int64]*User
	mu    sync.RWMutex
}

func NewUserManager() *UserManager {
	return &UserManager{
		users: make(map[int64]*User),
	}
}

func (um *UserManager) AddUser(userName, contact string) int64 {
	um.mu.Lock()
	defer um.mu.Unlock()
	user := NewUser(userName, contact)
	um.users[user.id] = user
	return user.id
}

func (um *UserManager) GetUser(id int64) (*User, bool) {
	um.mu.RLock()
	defer um.mu.RUnlock()
	user, ok := um.users[id]
	return user, ok
}
