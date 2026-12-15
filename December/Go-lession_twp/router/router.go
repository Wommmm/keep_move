package router

import (
	"go-learning/handler"
	"go-learning/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(h *handler.UserHandler) *gin.Engine {
	r := gin.Default()

	users := r.Group("/users")
	{
		users.GET("", h.GetAll)
		users.GET("/:id", h.GetByID)
		users.POST("", middleware.Auth, h.Create)
		users.PUT("/:id", middleware.Auth, h.Update)
		users.DELETE("/:id", middleware.Auth, h.Delete)
	}

	return r
}
