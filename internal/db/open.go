// Package maintaining DB related stuff
package db

import (
	"database/sql"

	_ "github.com/ncruces/go-sqlite3/driver"
)

// DB with access to "vrote_data" sqlite file.
var DB *sql.DB

// Opens and exposes DB
func Open() (err error) {
	DB, err = sql.Open("sqlite3", "vrote_data.NEVER_SHARE.sqlite3")
	return err
}

// Init creates the required tables if they don't exist.
func Init() error {
	_, err := DB.Exec(`CREATE TABLE IF NOT EXISTS projects (
		id                     INTEGER PRIMARY KEY AUTOINCREMENT,
		name                   TEXT    NOT NULL,
		git_repo_ssh_link      TEXT    NOT NULL,
		git_branch             TEXT    NOT NULL DEFAULT 'main',
		private_repo_deploy_key TEXT   NOT NULL DEFAULT '',
		last_sha               TEXT    NOT NULL DEFAULT '',
		container_id           TEXT    NOT NULL DEFAULT ''
	)`)
	return err
}
