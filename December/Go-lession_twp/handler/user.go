package handler

import (
	"net/http"

	"go-learning/dto"
	"go-learning/model"
	"go-learning/repository"
	"go-learning/service"

	"github.com/gin-gonic/gin"
)

func GetUser(c *gin.Context) {
	id := c.Param("id")

	u, ok := repository.GetUser(id)

	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, toUserResponse(u))
}

func ListUsers(c *gin.Context) {
	name := c.Query("name")

	users := repository.ListUsers(name)

	result := make([]dto.UserResponse, 0, len(users))

	for _, u := range users {
		result = append(result, toUserResponse(u))
	}

	c.JSON(http.StatusOK, result)
}

func CreateUser(c *gin.Context) {
	var req dto.UserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user data",
		})
		return
	}

	u := model.NewUser(req.Name, *req.Age)

	id, u, err := service.CreateUser(u)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := dto.CreateUserResponse{
		ID:   id,
		Name: u.Name,
		Age:  u.Age,
	}

	c.JSON(http.StatusCreated, response)
}

func UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var req dto.UserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user data",
		})
		return
	}

	u := model.NewUser(req.Name, *req.Age)

	u, err := service.UpdateUser(id, u)

	if err == service.ErrUserNotFound {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, toUserResponse(u))
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")

	ok := repository.DeleteUser(id)

	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User deleted",
	})
}

func toUserResponse(u model.User) dto.UserResponse {
	return dto.UserResponse{
		Name: u.Name,
		Age:  u.Age,
	}
}
