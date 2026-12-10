package main

import (
	"fmt"

	"go-learning/handler"
	"go-learning/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.Use(middleware.Timing)

	public := r.Group("/users")

	public.GET("", handler.ListUsers)
	public.GET("/:id", handler.GetUser)

	protected := r.Group("/users")

	protected.Use(middleware.Auth)

	protected.POST("", handler.CreateUser)
	protected.PUT("/:id", handler.UpdateUser)
	protected.DELETE("/:id", handler.DeleteUser)

	if err := r.Run("127.0.0.1:8080"); err != nil {
		fmt.Println(err)
	}
}
