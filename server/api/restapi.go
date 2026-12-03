package api

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func SetupRestAPI() *gin.Engine {
	router := gin.Default()

	if router == nil {
		log.Fatalf("%v | Failed to initialize Rest API Go : gin", time.Now())
	}

	log.Printf("%v | Rest API Go : gin initialized successfully", time.Now())

	return router
}
