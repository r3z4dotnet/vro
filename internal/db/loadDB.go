package db

import (
	"tangled.org/sillyrez.tngl.sh/vrote/internal/db/db_helpers"
	log "tangled.org/sillyrez.tngl.sh/vrote/pkg/sml"
)

func LoadDB() {
	log.Log("Loading DB")

	db_helpers.ConnectToDB()
	Exec(db_helpers.Schema)

	log.Log("Loaded DB")
}
