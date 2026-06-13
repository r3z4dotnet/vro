package cycle

import (
	"time"

	projectCycle_helpers "tangled.org/sillyrez.tngl.sh/vrote/internal/projectCycle/helpers"
)

func InitCycle() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		projectCycle_helpers.CycleRun()
	}
}
