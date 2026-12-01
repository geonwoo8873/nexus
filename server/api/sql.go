package api

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/lib/pq"
)

func ConnectSQLClient() {
	db, err := sql.Open("postgres", "user=username dbname=mydb sslmode=disable")
	if err != nil {
		panic(err)
	}

	log.Printf("%v Connected to SQL database", time.Now())

	defer db.Close()
}
