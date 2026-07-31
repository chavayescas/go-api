package main

import (
	"github.com/gin-gonic/gin"
	"hello.com/internal/config"
	"hello.com/internal/database"
	"hello.com/internal/models"
	"hello.com/internal/routes"
)

func main() {
	config := config.Load()
	database.Connect(config.DBName)

	database.DB.AutoMigrate(&models.User{})

	router := gin.Default()

	routes.Setup(router)

	router.Run(":" + config.Port)
}
