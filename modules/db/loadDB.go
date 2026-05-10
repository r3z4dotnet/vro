package db

import (
	"tangled.org/sillyrez.tngl.sh/vrote/modules/db/db_helpers"
	"tangled.org/sillyrez.tngl.sh/vrote/modules/log"
)

func LoadDB() {
	log.Log("Loading DB")

	db_helpers.ConnectToDB()
	Exec(db_helpers.Schema)

	log.Log("Loaded DB")
}
