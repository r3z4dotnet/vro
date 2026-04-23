package deploy

import (
	"fmt"
	"net/http"
)

func staticServe(folder int, buildOutputFolder string, port int) {
	projectPath := fmt.Sprintf(".vrote_files/projects/%d/%s", folder, buildOutputFolder)
	deploymentAddress := fmt.Sprintf(":%d", port)

	fileServer := http.FileServer(http.Dir(projectPath))
	mux := http.NewServeMux()
	mux.Handle("/", fileServer)

	http.ListenAndServe(deploymentAddress, mux)
}
