package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateUser(userEmail string, userName string, userPassword string) {
	r.Get("/api/v1/create-user", func(gin *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"email":    userEmail,
			"username": userName,
			"password": userPassword,
		})
	})
}
