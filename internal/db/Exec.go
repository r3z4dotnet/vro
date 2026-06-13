package db

import (
	"database/sql"

	"tangled.org/sillyrez.tngl.sh/vrote/internal/db/db_helpers"
	log "tangled.org/sillyrez.tngl.sh/vrote/pkg/sml"
)

func Exec(queryText string) sql.Result {
	log.Log("Executing Query")

	result, err := db_helpers.DB.Exec(queryText)
	if err != nil {
		log.Fatal(err.Error())
	}

	log.Log("Executed Query")

	return result
}
