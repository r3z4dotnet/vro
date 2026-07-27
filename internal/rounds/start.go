// Package maintaining deployment rounds
package rounds

import (
	"time"
)

// Starts the cycle of deployment rounds
func Start() {
	round()

	roundTicker := time.NewTicker(15 * time.Second)
	for range roundTicker.C {
		round()
	}
}
