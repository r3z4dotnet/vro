package deploy

import (
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"

	"tangled.org/sillyrez.tngl.sh/vrote/lib/utils"
)

func staticServe(folder int, buildOutputFolder string, port int) {

	projectPath := filepath.Join(utils.HomeDir, ".vrote", "projects", strconv.Itoa(folder), buildOutputFolder)
	deploymentAddress := fmt.Sprintf(":%d", port)

	fileServer := http.FileServer(http.Dir(projectPath))
	mux := http.NewServeMux()
	mux.Handle("/", fileServer)

	http.ListenAndServe(deploymentAddress, mux)
}
