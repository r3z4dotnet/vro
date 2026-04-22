package deploy

import (
	"fmt"
	"net/http"
)

func deploy(index int, project project) {
	projectPath := fmt.Sprintf(".vrote_files/projects/%d/%s", index, project.BuildOutput)
	deploymentAddress := fmt.Sprintf(":%d", project.Port)

	fileServer := http.FileServer(http.Dir(projectPath))
	mux := http.NewServeMux()
	mux.Handle("/", fileServer)

	http.ListenAndServe(deploymentAddress, mux)
}
