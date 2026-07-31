package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	// Crear el router
	router := setupRouter()

	// Iniciar servidor
	router.Run(":8080")
}

func setupRouter() *gin.Engine {
	router := gin.Default()

	// Configurar rutas
	router.GET("/", helloWorld)
	router.GET("/ping", ping)

	return router
}

// Handler para la ruta principal
func helloWorld(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "¡Hola Mundo desde Gin!",
		"status":  "success",
	})
}

// Handler adicional de ejemplo
func ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
		"status":  "success",
	})
}
