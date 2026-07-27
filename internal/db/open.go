// Package maintaining DB related stuff
package db

import (
	"database/sql"

	_ "github.com/ncruces/go-sqlite3"
)

// DB with access to "vrote_data" sqlite file.
var DB *sql.DB

// Opens and exposes DB
func Open() (err error) {
	DB, err = sql.Open("sqlite3", "vrote_data.NEVER_SHARE.sqlite3")
	return err
}
