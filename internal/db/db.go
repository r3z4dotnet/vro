package db

import (
	"database/sql"
	"log"

	_ "github.com/ncruces/go-sqlite3"
)

func IntiDB() {
	DB, err := sql.Open("sqlite3", "demo.db")
	if err != nil {
		log.Fatal(err)
	}
	defer DB.Close()
}
