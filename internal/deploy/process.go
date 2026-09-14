package deploy

import (
	"tangled.org/sillyrez.tngl.sh/vrote/internal/db"
	"tangled.org/sillyrez.tngl.sh/vrote/internal/git"
)

func Process(deploymentInfo db.DeploymentInfoStruct) error {
	sha, err := git.GetSHA(deploymentInfo.GitRepoSSHLink, deploymentInfo.GitBranch, deploymentInfo.PrivateRepoDeployKey)
	if err != nil {
		return err
	}

	if sha != sha {
	}

	return nil
}
