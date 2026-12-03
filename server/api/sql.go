package api

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/lib/pq"
)

func ConnectSQLClient() {
	db, err := sql.Open("postgres", "user=postgres dbname=devdb sslmode=disable")
	if err != nil {
		log.Printf("%v Connecting Fail to SQL database", time.Now())
		panic(err)
	}

	log.Printf("%v Connected to SQL database", time.Now())

	defer db.Close()
}
