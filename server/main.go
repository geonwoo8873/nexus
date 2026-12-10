package main

import (
	"server/api"
)

func main() {
	api.ConnectSQLClient()
	api.SetupRestAPI()
}
