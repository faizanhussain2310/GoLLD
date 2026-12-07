package main

import (
	"sync"
	"sync/atomic"
)

type User struct {
	userId int32
	name   string
	email  string
}

func (u *User) Name() string {
	return u.name
}

var incrementalUserId int32

func CreateUser(name, email string) *User {
	return &User {
		userId:   atomic.AddInt32(&incrementalUserId, 1),
		name:     name,
		email:    email,
	}
}

type UserManager struct {
	users map[int32]*User
	mu    sync.RWMutex
}

func NewUserManager() *UserManager {
	return &UserManager{
		users: make(map[int32]*User),
	}
}

func (um *UserManager) AddUser(name, email string) int32 {
	um.mu.Lock()
	defer um.mu.Unlock()
	user := CreateUser(name, email)
	um.users[user.userId] = user
	return user.userId
}

func (um *UserManager) IsUserPresent(userId int32) bool {
	um.mu.RLock()
	defer um.mu.RUnlock()
	_, ok := um.users[userId]
	return ok
}

func (um *UserManager) LookupUser(userId int32) (*User, bool) {
	um.mu.RLock()
	defer um.mu.RUnlock()
	user, ok := um.users[userId]
	return user, ok
}
