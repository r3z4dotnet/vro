// Package maintaining deployment rounds
package rounds

import (
	"log/slog"
	"time"
)

// Starts the ticking of deployment rounds
func Start() {
	err := round()
	if err != nil {
		slog.Error("Failed deployment round tick", "err", err)
	}

	roundTicker := time.NewTicker(15 * time.Second)
	for range roundTicker.C {
		err := round()
		if err != nil {
			slog.Error("Failed deployment round tick", "err", err)
		}
	}
}
