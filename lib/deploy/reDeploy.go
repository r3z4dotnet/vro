package deploy

import (
	"path/filepath"
	"regexp"
	"strconv"

	"tangled.org/sillyrez.tngl.sh/vrote/lib/types"
	"tangled.org/sillyrez.tngl.sh/vrote/lib/utils"
)

func ReDeploy(folder int, project types.ProjectsStruct) {

	if project.AutoDeployRegex == `(?!)` || project.AutoDeployRegex == `` {
		return
	}

	utils.RunCommand(
		filepath.Join(utils.HomeDir, ".vrote", "projects", strconv.Itoa(folder)),
		"git fetch",
	)

	upToDate, _ := utils.RunCommand(
		filepath.Join(utils.HomeDir, ".vrote", "projects", strconv.Itoa(folder)),
		"git rev-list --count HEAD..@{u}",
	)

	if upToDate != "0" {
		commitMessage, _ := utils.RunCommand(
			filepath.Join(utils.HomeDir, ".vrote", "projects", strconv.Itoa(folder)),
			"git log -1 --pretty=%B @{u}",
		)

		matched, err := regexp.MatchString(project.AutoDeployRegex, commitMessage)
		if err != nil {
			panic(err)
		}

		if matched {
			go Deploy(folder, project, false)
		}
	}
}
