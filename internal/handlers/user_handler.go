package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"hello.com/internal/database"
	"hello.com/internal/models"
)

func CreateUser(c *gin.Context) {

	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	if err := database.DB.Create(&user).Error; err != nil {

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, user)
}

func GetUsers(c *gin.Context) {

	var users []models.User

	database.DB.Find(&users)

	c.JSON(http.StatusOK, users)
}

func GetUser(c *gin.Context) {

	id := c.Param("id")

	var user models.User

	if err := database.DB.First(&user, id).Error; err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"message": "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, user)
}

func UpdateUser(c *gin.Context) {

	id := c.Param("id")

	var user models.User

	if err := database.DB.First(&user, id).Error; err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"message": "Not found",
		})
		return
	}

	var input models.User

	c.ShouldBindJSON(&input)

	user.Name = input.Name
	user.Email = input.Email

	database.DB.Save(&user)

	c.JSON(http.StatusOK, user)
}

func DeleteUser(c *gin.Context) {

	id := c.Param("id")

	database.DB.Delete(&models.User{}, id)

	c.JSON(http.StatusOK, gin.H{
		"message": "Deleted",
	})
}
