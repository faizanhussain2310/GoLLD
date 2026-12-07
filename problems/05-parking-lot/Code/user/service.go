package user
type UserService struct {
	repository *UserRepository
}

func NewUserService(repository *UserRepository) *UserService {
	return &UserService{
		repository: repository,
	}
}

func (us *UserService) CreateUser(user *User) error {
	err := us.repository.save(user)
	return err
}

func (us *UserService) GetUser(id string) (*User, error) {
	user, err := us.repository.get(id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (us *UserService) DeleteUser(userId string) error {
	err := us.repository.delete(userId)
	return err
}
