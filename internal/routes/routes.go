package routes

import (
	"github.com/gin-gonic/gin"
	"hello.com/internal/handlers"
)

func Setup(router *gin.Engine) {

	router.GET("/users", handlers.GetUsers)
	router.GET("/users/:id", handlers.GetUser)

	router.POST("/users", handlers.CreateUser)

	router.PUT("/users/:id", handlers.UpdateUser)

	router.DELETE("/users/:id", handlers.DeleteUser)
}
