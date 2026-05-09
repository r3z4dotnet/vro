package db

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

func LoadDataBase() {
	db, err := sql.Open("sqlite", "vrote.sqlite")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT UNIQUE NOT NULL
		);
	`)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("done")
}
