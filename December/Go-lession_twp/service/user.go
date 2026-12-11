package service

import (
	"errors"
	"strings"

	"go-learning/repository"
	"go-learning/model"
)

var ErrInvalidName = errors.New("Name cannot be blank")
var ErrUserNotFound = errors.New("User not found")

func normalizeUser(u model.User) (model.User, error) {
	u.Name = strings.TrimSpace(u.Name)

	if u.Name == "" {
		return u, ErrInvalidName
	}

	return u, nil
}

func CreateUser(u model.User) (string, model.User, error) {
	u, err := normalizeUser(u)

	if err != nil {
		return "", u, err
	}

	id := repository.CreateUser(u)

	return id, u, nil
}

func UpdateUser(id string, u model.User) (model.User, error) {
	u, err := normalizeUser(u)

	if err != nil {
		return u, err
	}

	ok := repository.UpdateUser(id, u)

	if !ok {
		return u, ErrUserNotFound
	}

	return u, nil
}
