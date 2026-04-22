package deploy

func DeployQueue() {
	readProjects()

	for index, project := range projects {
		deploy(index, project)
	}

}
