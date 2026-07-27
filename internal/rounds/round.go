package rounds

import (
	"log/slog"

	"tangled.org/sillyrez.tngl.sh/vrote/internal/db"
	"tangled.org/sillyrez.tngl.sh/vrote/internal/deploy"
)

// Single tick of the round of deployments
func round() error {
	// Get deployments list from DB
	deploymentsList, err := db.DB.Query("SELECT * FROM projects")
	if err != nil {
		return err
	}
	defer deploymentsList.Close()

	// Run through the list, get the deployment info and then sends it to be processed
	for deploymentsList.Next() {
		var deploymentInfo db.DeploymentInfoStruct
		err := deploymentsList.Scan(
			&deploymentInfo.ID,
			&deploymentInfo.Name,
			&deploymentInfo.GitRepoSSHLink,
			&deploymentInfo.GitBranch,
			&deploymentInfo.PrivateRepoDeployKey,
		)
		if err != nil {
			slog.Error("Failed to scan deployment info", "err", err)
			continue
		}

		go func() {
			err := deploy.Process(deploymentInfo)
			if err != nil {
				slog.Error("Deployment processing failed", "deployment", deploymentInfo.ID, "err", err)
			}
		}()
	}

	// Check if there were any errors during the reading of the list
	if deploymentsList.Err() != nil {
		return err
	}
	return nil

}
