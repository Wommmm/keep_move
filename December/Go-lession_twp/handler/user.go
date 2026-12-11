package handler

import (
	"net/http"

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

	c.JSON(http.StatusOK, u)
}

func ListUsers(c *gin.Context) {
	name := c.Query("name")

	result := repository.ListUsers(name)

	c.JSON(http.StatusOK, result)
}

func CreateUser(c *gin.Context) {
	var u model.User

	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user data",
		})
		return
	}

	id, u, err := service.CreateUser(u)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":   id,
		"name": u.Name,
		"age":  u.Age,
	})
}

func UpdateUser(c *gin.Context) {
	id := c.Param("id")

	var u model.User

	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid user data",
		})
		return
	}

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

	c.JSON(http.StatusOK, u)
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
