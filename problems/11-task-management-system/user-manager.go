package main

type UserManager struct {
	users map[int64]*User
}

func NewUserManager() *UserManager {
	return &UserManager{
		users: make(map[int64]*User),
	}
}

func (um *UserManager) AddUser(user *User) {
	um.users[user.UserId] = user
}

func (um *UserManager) GetUser(userId int64) *User {
	return um.users[userId]
}
