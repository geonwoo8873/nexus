package api

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func SetupRestAPI() *gin.Engine {
	router := gin.Default()

	log.Printf("%v Starting Rest API Go : gin", time.Now())

	return router
}
