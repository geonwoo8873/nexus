package main

import "github.com/gin-gonic/gin"

func runtime() {
	router := gin.Default()

	router.Run(":8080")
}

func main() {
	runtime()
}
