package db

import (
	"database/sql"

	"tangled.org/sillyrez.tngl.sh/vrote/modules/db/db_helpers"
	"tangled.org/sillyrez.tngl.sh/vrote/modules/log"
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
