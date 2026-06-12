package projectCycle_helpers

import "tangled.org/sillyrez.tngl.sh/vrote/modules/db"

func TotalProjects() int {
	var count int
	db.Query("SELECT COUNT(*) FROM projects").Scan(&count)
	return count
}
