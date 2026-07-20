package main

import (
	"log/slog"

	"tangled.org/sillyrez.tngl.sh/vrote/internal/db"
)

func main() {

	slog.Info("hi")
	db.IntiDB()

	slog.Info("hi")
}
