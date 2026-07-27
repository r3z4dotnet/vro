package rounds

import (
	"log/slog"

	"tangled.org/sillyrez.tngl.sh/vrote/internal/db"
	"tangled.org/sillyrez.tngl.sh/vrote/internal/git"
)

type deploymentsType struct {
	id                   int
	name                 string
	gitRepoSSHLink       string
	gitBranch            string
	privateRepoDeployKey string
}

func round() {
	deployments, err := db.DB.Query("SELECT * FROM projects")
	if err != nil {
		slog.Error("DB Reading Failed", "err", err)
	}
	defer deployments.Close()

	for deployments.Next() {
		var deployment deploymentsType

		deployments.Scan(&deployment.id, &deployment.name, &deployment.gitRepoSSHLink, &deployment.gitBranch, &deployment.privateRepoDeployKey)

		if git.CheckSHA(deployment.gitRepoSSHLink, deployment.gitBranch, deployment.privateRepoDeployKey) == deployment.privateRepoDeployKey {

		}

	}

	if deployments.Err() != nil {
		slog.Error("Something went wrong while reading rows", "err", err)
	}

}
