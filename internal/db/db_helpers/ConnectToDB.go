package db_helpers

import (
	"database/sql"

	_ "modernc.org/sqlite"

	log "tangled.org/sillyrez.tngl.sh/vrote/pkg/sml"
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
