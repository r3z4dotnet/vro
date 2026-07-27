// Main server startup module
package main

import (
	"log/slog"
	"os"

	"tangled.org/sillyrez.tngl.sh/vrote/internal/db"
	"tangled.org/sillyrez.tngl.sh/vrote/internal/rounds"
)

// Opens DB, Starts webserver and starts deployment rounds
func main() {
	// Opening DB
	slog.Info("Opening DB")
	err := db.Open()
	if err != nil {
		slog.Error("Failed to open DB", "err", err)
		os.Exit(1)
	}

	// Starting Web Server
	slog.Info("Starting Deployment Rounds")

	// Starting Deployment Rounds
	slog.Info("Starting Deployment Rounds")
	rounds.Start()
}
