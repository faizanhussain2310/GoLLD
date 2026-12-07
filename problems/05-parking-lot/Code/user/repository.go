package user

import (
	"errors"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
)

type UserRepository struct {
	store map[string]*User
}

func NewUserRepository() *UserRepository {
	return &UserRepository{
		store: make(map[string]*User),
	}
}

func (ur *UserRepository) save(user *User) error {
	if _, ok := ur.store[user.Id]; ok {
		return ErrUserAlreadyExists
	}
	ur.store[user.Id] = user
	return nil
}

func (ur *UserRepository) get(id string) (*User, error) {
	user, ok := ur.store[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return user, nil
}

func (ur *UserRepository) delete(id string) error {
	if _, ok := ur.store[id]; !ok {
		return ErrUserNotFound
	}
	delete(ur.store, id)
	return nil
}
