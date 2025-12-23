package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go-crud-api/internal/models"
)

var users = []models.User{
	{ID: "1", Name: "Shivakant", Email: "shiv@gmail.com"},
}

// GET
func GetUsers(c *gin.Context) {
	c.JSON(http.StatusOK, users)
}

// POST
func CreateUser(c *gin.Context) {
	var newUser models.User

	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	users = append(users, newUser)
	c.JSON(http.StatusCreated, newUser)
}

// PUT
func UpdateUser(c *gin.Context) {
	id := c.Param("id")

	for i, user := range users {
		if user.ID == id {
			c.ShouldBindJSON(&users[i])
			c.JSON(http.StatusOK, users[i])
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
}

// DELETE
func DeleteUser(c *gin.Context) {
	id := c.Param("id")

	for i, user := range users {
		if user.ID == id {
			users = append(users[:i], users[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
}
