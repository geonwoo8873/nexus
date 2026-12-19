package main

import (
	"github.com/gin-gonic/gin"
)

func runtime() {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	router.Run(":20100")
}

func main() {
	runtime()
}
