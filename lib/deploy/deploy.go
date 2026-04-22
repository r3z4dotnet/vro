package deploy

import (
	"encoding/json"
	"fmt"
	"os"
)

func Deploy() {
	file, err := os.ReadFile(".vrote_files/projects.json")
	if err != nil {
		panic(err)
	}

	type project struct {
		Name       string `json:"name"`
		Folder     string `json:"folder"`
		Git        string `json:"git"`
		LastPulled string `json:"last_pulled"`
	}

	var projects []project
	err = json.Unmarshal(file, &projects)
	if err != nil {
		panic(err)
	}

	fmt.Println(projects)
}
