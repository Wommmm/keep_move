package handler

import (
	"net/http"

	"go-learning/repository"
	"go-learning/user"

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
	var u user.User

	if err := c.ShouldBindJSON(&u); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "Invalid user data",
			"detail": err.Error(),
		})
		return
	}

	id := repository.CreateUser(u)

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

	ok := repository.UpdateUser(id, u)

	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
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
