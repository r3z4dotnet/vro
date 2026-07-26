package rounds

import (
	"log/slog"

	"tangled.org/sillyrez.tngl.sh/vrote/internal/db"
)

type deploymentsType struct {
	id                   int
	name                 string
	gitRepoSSHLink       string
	privateRepoDeployKey string
	lastGitSHA           string
}

func round(initial bool) {
	deployments, err := db.DB.Query("SELECT * FROM projects")
	if err != nil {
		slog.Error("DB Reading Failed", "err", err)
	}
	defer deployments.Close()

	for deployments.Next() {
		var deployment deploymentsType

		deployments.Scan(&deployment.id, &deployment.name, &deployment.gitRepoSSHLink, &deployment.privateRepoDeployKey, &deployment.lastGitSHA)

		if initial {

		}

	}

	if deployments.Err() != nil {
		slog.Error("Something went wrong while reading rows", "err", err)
	}

}
