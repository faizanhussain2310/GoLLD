package main

import "sync/atomic"

type User struct {
	accountId      int64
	name           string
	email          string
	fundsAvailable int64
	fundsLocked    int64
}

var incrementalAccountId int64

func NewUser(name string, email string) *User {
	return &User{
		accountId:      atomic.AddInt64(&incrementalAccountId, 1),
		name:           name,
		email:          email,
		fundsAvailable: 0,
		fundsLocked:    0,
	}
}

func (u *User) AddFunds(amount int64) {
	u.fundsAvailable += amount
}

func (u *User) LockFunds(amount int64) error {
	if u.fundsAvailable-u.fundsLocked < amount {
		return ErrNotEnoughFunds
	}
	u.fundsLocked += amount
	return nil
}

func (u *User) ReduceFunds() error {
	if u.fundsLocked == 0 {
		return ErrNoLockedFunds
	}
	u.fundsAvailable -= u.fundsLocked
	u.fundsLocked = 0
	return nil
}

func (u *User) UnlockFunds() {
	u.fundsLocked = 0
}

func (u *User) Withdraw(amount int64) error {
	if u.fundsAvailable-u.fundsLocked < amount {
		return ErrNotEnoughFunds
	}
	u.fundsAvailable -= amount
	return nil
}

// UserManager is lock-free: callers must hold the coordinator lock (s.mu).
type UserManager struct {
	users map[int64]*User
}

func NewUserManager() *UserManager {
	return &UserManager{
		users: make(map[int64]*User),
	}
}

func (um *UserManager) AddUser(name, email string) int64 {
	user := NewUser(name, email)
	um.users[user.accountId] = user
	return user.accountId
}

func (um *UserManager) getUser(accountId int64) (*User, error) {
	user, ok := um.users[accountId]
	if !ok {
		return nil, ErrInvalidAccount
	}
	return user, nil
}

func (um *UserManager) AddFunds(accountId int64, amount int64) error {
	user, err := um.getUser(accountId)
	if err != nil {
		return err
	}
	user.AddFunds(amount)
	return nil
}

func (um *UserManager) LockFunds(accountId int64, amount int64) error {
	user, err := um.getUser(accountId)
	if err != nil {
		return err
	}
	return user.LockFunds(amount)
}

func (um *UserManager) ReduceFunds(accountId int64) error {
	user, err := um.getUser(accountId)
	if err != nil {
		return err
	}
	return user.ReduceFunds()
}

func (um *UserManager) UnlockFunds(accountId int64) error {
	user, err := um.getUser(accountId)
	if err != nil {
		return err
	}
	user.UnlockFunds()
	return nil
}

func (um *UserManager) Withdraw(accountId int64, amount int64) error {
	user, err := um.getUser(accountId)
	if err != nil {
		return err
	}
	return user.Withdraw(amount)
}

func (um *UserManager) IsAccountValid(accountId int64) bool {
	_, ok := um.users[accountId]
	return ok
}
