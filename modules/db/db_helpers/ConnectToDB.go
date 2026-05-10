package db_helpers

import (
	"database/sql"

	_ "modernc.org/sqlite"

	"tangled.org/sillyrez.tngl.sh/vrote/modules/log"
)

var DB *sql.DB
var err error

func ConnectToDB() {
	log.Log("Connecting To DB")
	DB, err = sql.Open("sqlite", ".vrote/vrote.db")
	if err != nil {
		log.Fatal(err.Error())
	}
	log.Log("Connected To DB")
}
