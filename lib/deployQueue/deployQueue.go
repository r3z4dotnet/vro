package deployQueue

import (
	"time"

	"tangled.org/sillyrez.tngl.sh/vrote/lib/deploy"
)

func DeployQueue() {
	readProjects()

	for folder, project := range projects {
		go deploy.Deploy(folder, project, false)
	}

	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		for folder, project := range projects {
			go deploy.ReDeploy(folder, project)
		}
	}
}
