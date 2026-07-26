package rounds

import (
	"time"
)

func Start() {
	round(true)

	roundTicker := time.NewTicker(15 * time.Second)
	for range roundTicker.C {
		round(false)
	}
}
