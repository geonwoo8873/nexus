package main

import (
	"server/api"
)

func main() {
	api.ConnectSQLClient()

	router := api.SetupRestAPI()
	router.Run(":8080")
}
