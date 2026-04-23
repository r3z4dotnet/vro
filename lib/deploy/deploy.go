package deploy

import (
	"tangled.org/sillyrez.tngl.sh/vrote/lib/types"
)

func Deploy(index int, project types.ProjectType, resetCache bool) {

	serve(index, project.BuildOutputFolder, project.Port)
}
