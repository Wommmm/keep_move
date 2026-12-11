package repository

import (
	"strconv"
	"sync"

	"go-learning/model"
)

var users = map[string]model.User{
	"1": model.NewUser("Tom", 20),
	"2": model.NewUser("Alice", 25),
	"3": model.NewUser("Jack", 30),
}

var mu sync.RWMutex
var nextID = 4

func GetUser(id string) (model.User, bool) {
	mu.RLock()
	defer mu.RUnlock()

	u, ok := users[id]

	return u, ok
}

func ListUsers(name string) []model.User {
	mu.RLock()
	defer mu.RUnlock()

	result := make([]model.User, 0)

	for _, u := range users {
		if name == "" || u.Name == name {
			result = append(result, u)
		}
	}

	return result
}

func CreateUser(u model.User) string {
	mu.Lock()
	defer mu.Unlock()

	id := strconv.Itoa(nextID)
	nextID++

	users[id] = u

	return id
}

func UpdateUser(id string, u model.User) bool {
	mu.Lock()
	defer mu.Unlock()

	if _, ok := users[id]; !ok {
		return false
	}

	users[id] = u

	return true
}

func DeleteUser(id string) bool {
	mu.Lock()
	defer mu.Unlock()

	if _, ok := users[id]; !ok {
		return false
	}

	delete(users, id)

	return true
}
