package deploy

import (
	"encoding/json"
	"os"
)

type project struct {
	Name       string `json:"name"`
	Folder     string `json:"folder"`
	Git        string `json:"git"`
	LastPulled string `json:"last_pulled"`
}

var projects []project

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
