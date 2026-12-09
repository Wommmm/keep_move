package main

import (
	"fmt"
	"go-learning/user"
	"net/http"

	"github.com/gin-gonic/gin"
)

func getUser(c *gin.Context) {
	u := user.NewUser("tom", 25)

	c.JSON(http.StatusOK, u)
}

func main() {
	r := gin.Default()

	r.GET("/user", getUser)

	err := r.Run("127.0.0.1:8080")
	if err != nil {
		fmt.Println(err)
	}
}
