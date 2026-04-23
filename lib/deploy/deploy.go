package deploy

import (
	"tangled.org/sillyrez.tngl.sh/vrote/lib/types"
)

func Deploy(index int, project types.ProjectsStruct, resetCache bool) {

	staticServe(index, project.BuildOutputFolder, project.Port)
}
