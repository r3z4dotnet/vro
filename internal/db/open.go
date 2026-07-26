package db

import (
	"database/sql"
	"log/slog"

	_ "github.com/ncruces/go-sqlite3"
)

var DB *sql.DB

func Open() {
	var err error

	DB, err = sql.Open("sqlite3", "vrote_data.NEVER_SHARE.sqlite3")
	if err != nil {
		slog.Error("DB Opening Failed", "err", err)
	}
}
