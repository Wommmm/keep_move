package service

import (
	"errors"
	"strings"

	"go-learning/model"
	"go-learning/repository"

	"gorm.io/gorm"
)

var ErrInvalidName = errors.New("Name cannot be blank")
var ErrUserNotFound = errors.New("User not found")

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) GetAll(name string) ([]model.User, error) {
	return s.repo.GetAll(name)
}

func (s *UserService) GetByID(id uint) (*model.User, error) {
	user, err := s.repo.GetByID(id)
	return user, userLookupError(err)
}

func (s *UserService) Create(name string, age int) (*model.User, error) {
	user, err := normalizeUser(name, age)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) Update(id uint, name string, age int) (*model.User, error) {
	user, err := normalizeUser(name, age)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Update(id, user.Name, user.Age); err != nil {
		return nil, userLookupError(err)
	}
	user.ID = id
	return user, nil
}

func (s *UserService) Delete(id uint) error {
	return userLookupError(s.repo.Delete(id))
}

func normalizeUser(name string, age int) (*model.User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrInvalidName
	}

	return &model.User{Name: name, Age: age}, nil
}

func userLookupError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrUserNotFound
	}
	return err
}
