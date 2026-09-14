package deploy

import "tangled.org/sillyrez.tngl.sh/vrote/internal/db"

// UpdateDeployment persists the latest SHA and container ID back to the DB.
func UpdateDeployment(id int, sha, containerID string) error {
	_, err := db.DB.Exec(
		"UPDATE projects SET last_sha = ?, container_id = ? WHERE id = ?",
		sha, containerID, id,
	)
	return err
}
