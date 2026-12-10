package handler

import (
	"net/http"
	"strconv"
	"sync"

	"go-learning/user"

	"github.com/gin-gonic/gin"
)

var users = map[string]user.User{
	"1": user.NewUser("Tom", 20),
	"2": user.NewUser("Alice", 25),
	"3": user.NewUser("Jack", 30),
}

var mu sync.RWMutex
var nextID = 4

func GetUser(c *gin.Context) {
	id := c.Param("id")

	mu.RLock()
	u, ok := users[id]
	mu.RUnlock()

	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, u)
}

func ListUsers(c *gin.Context) {
	name := c.Query("name")

	result := make([]user.User, 0)

	mu.RLock()

	for _, u := range users {
		if name == "" || u.Name == name {
			result = append(result, u)
		}
	}

	mu.RUnlock()

	c.JSON(http.StatusOK, result)
}

func CreateUser(c *gin.Context) {
	var u user.User

	err := c.ShouldBindJSON(&u)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid user data",
			"detail": err.Error(),
		})
		return
	}
	mu.Lock()

	id := strconv.Itoa(nextID)
	nextID++
	users[id] = u

	mu.Unlock()

	c.JSON(http.StatusCreated, gin.H{
		"id":   id,
		"name": u.Name,
		"age":  u.Age,
	})
}

func UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var u user.User

	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid user data",
			"detail": err.Error(),
		})
		return
	}

	mu.Lock()

	_, ok := users[id]

	if !ok {
		mu.Unlock()

		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}

	users[id] = u

	mu.Unlock()

	c.JSON(http.StatusOK, u)
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")

	mu.Lock()

	_, ok := users[id]

	if !ok {
		mu.Unlock()

		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}

	delete(users, id)

	mu.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"message": "User deleted",
	})
}
