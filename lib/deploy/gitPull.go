package deploy

import (
	"fmt"
	"path/filepath"

	"tangled.org/sillyrez.tngl.sh/vrote/lib/utils"
)

func gitPull(folder int, gitSource string) {

	utils.RunCommand(
		filepath.Join(utils.HomeDir, ".vrote", "projects"),
		fmt.Sprintf("rm -rf %d", folder),
	)

	utils.RunCommand(
		filepath.Join(utils.HomeDir, ".vrote", "projects"),
		fmt.Sprintf("git clone %s %d", gitSource, folder),
	)

}
