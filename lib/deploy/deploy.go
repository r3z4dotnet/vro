package deploy

import (
	"path/filepath"
	"strconv"

	"tangled.org/sillyrez.tngl.sh/vrote/lib/types"
	"tangled.org/sillyrez.tngl.sh/vrote/lib/utils"
)

func Deploy(folder int, project types.ProjectsStruct, onlyDeploy bool) {
	if !onlyDeploy {
		gitPull(folder, project.GitSource)

		utils.RunCommand(
			filepath.Join(utils.HomeDir, ".vrote", "projects", strconv.Itoa(folder)),
			project.InstallCommand,
		)

		utils.RunCommand(
			filepath.Join(utils.HomeDir, ".vrote", "projects", strconv.Itoa(folder)),
			project.BuildCommand,
		)
	}

	if project.StaticDeployment {
		staticServe(folder, project.BuildOutputFolder, project.Port)
	} else {
		utils.RunCommand(
			filepath.Join(utils.HomeDir, ".vrote", "projects", strconv.Itoa(folder)),
			project.DeployCommand,
		)
	}
}
