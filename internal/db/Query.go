package db

import (
	"database/sql"

	"tangled.org/sillyrez.tngl.sh/vrote/internal/db/db_helpers"
	log "tangled.org/sillyrez.tngl.sh/vrote/pkg/sml"
)

func Query(queryText string) *sql.Rows {
	log.Log("Querying Query")

	result, err := db_helpers.DB.Query(queryText)
	if err != nil {
		log.Fatal(err.Error())
	}

	log.Log("Queried Query")

	return result
}
