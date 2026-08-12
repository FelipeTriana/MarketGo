package user

import (
	"net/http"

	"github.com/FelipeTriana/MarketGo/internal/domain"
	"github.com/gin-gonic/gin"
)

func (h Handler) CreateUser(c *gin.Context) {

	var userCreateParams domain.User

	if err := c.BindJSON(&userCreateParams); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	insertedID, err := h.UserService.CreateUser(userCreateParams)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, gin.H{"id": insertedID})

}
