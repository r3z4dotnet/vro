package deploy

import (
	"fmt"

	"tangled.org/sillyrez.tngl.sh/vrote/lib/types"
	"tangled.org/sillyrez.tngl.sh/vrote/lib/utils"
)

func Deploy(folder int, project types.ProjectsStruct, onlyDeploy bool) {
	if !onlyDeploy {
		gitPull(folder, project.GitSource)

		utils.RunCommand(
			fmt.Sprintf("~/.vrote/projects/%d", folder),
			project.InstallCommand,
		)

		utils.RunCommand(
			fmt.Sprintf("~/.vrote/projects/%d", folder),
			project.BuildCommand,
		)
	}

	if project.StaticDeployment {
		staticServe(folder, project.BuildOutputFolder, project.Port)
	} else {
		utils.RunCommand(
			fmt.Sprintf("~/.vrote/projects/%d", folder),
			project.DeployCommand,
		)
	}
}
