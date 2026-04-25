package deploy

import (
	"fmt"

	"tangled.org/sillyrez.tngl.sh/vrote/lib/utils"
)

func gitPull(folder int, gitSource string) {

	utils.RunCommand(
		"~/.vrote/projects",
		fmt.Sprintf("rm -rf %d", folder),
	)

	utils.RunCommand(
		"~/.vrote/projects",
		fmt.Sprintf("git clone %s %d", gitSource, folder),
	)

}
