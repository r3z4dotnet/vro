package deployQueue

import (
	"tangled.org/sillyrez.tngl.sh/vrote/lib/deploy"
)

func DeployQueue() {
	readProjects()

	for index, project := range projects {
		deploy.Deploy(index, project, false)
	}

}
