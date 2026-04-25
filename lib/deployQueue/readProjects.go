package deployQueue

import (
	"tangled.org/sillyrez.tngl.sh/vrote/lib/types"

	"encoding/json"
	"os"
)

var projects []types.ProjectsStruct
var projectsJson types.ProjectsJsonStruct

func readProjects() {
	file, err := os.ReadFile("~/.vrote/projects.json")
	if err != nil {
		panic(err)
	}

	err = json.Unmarshal(file, &projectsJson)
	if err != nil {
		panic(err)
	}

	projects = projectsJson.Projects
}
