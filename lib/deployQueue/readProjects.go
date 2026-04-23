package deployQueue

import (
	"tangled.org/sillyrez.tngl.sh/vrote/lib/types"

	"encoding/json"
	"os"
)

var projects []types.ProjectsStruct

func readProjects() {
	file, err := os.ReadFile(".vrote_files/projects.json")
	if err != nil {
		panic(err)
	}

	err = json.Unmarshal(file, &projects)
	if err != nil {
		panic(err)
	}
}
