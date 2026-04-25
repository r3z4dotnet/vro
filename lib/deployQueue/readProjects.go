package deployQueue

import (
	"path/filepath"

	"tangled.org/sillyrez.tngl.sh/vrote/lib/types"
	"tangled.org/sillyrez.tngl.sh/vrote/lib/utils"

	"encoding/json"
	"os"
)

var projects []types.ProjectsStruct
var projectsJson types.ProjectsJsonStruct

func readProjects() {
	file, err := os.ReadFile(filepath.Join(utils.HomeDir, ".vrote", "projects.json"))
	if err != nil {
		panic(err)
	}

	err = json.Unmarshal(file, &projectsJson)
	if err != nil {
		panic(err)
	}

	projects = projectsJson.Projects
}
