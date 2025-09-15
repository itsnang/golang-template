package user

import "errors"

var ErrUserNotFound = errors.New("user not found")

type UserService interface {
	GetUsers() ([]*UserModel, error)
}

type service struct {
	repo IUserRepository
}

func InitializedService(r IUserRepository) UserService {
	return &service{repo: r}
}

func (s *service) GetUsers() ([]*UserModel, error) {
	return s.repo.FindAll()
}
