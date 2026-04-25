package main

import (
	"fmt"
	"path/filepath"

	"tangled.org/sillyrez.tngl.sh/vrote/lib/deployQueue"
	"tangled.org/sillyrez.tngl.sh/vrote/lib/utils"
)

func main() {
	fmt.Println("\n乁( •_•)ㄏ Hi there… I’m thankfully not a figment of your imagination, I’m real and working!")

	utils.InitHomeDir()

	utils.RunCommand(
		filepath.Join(utils.HomeDir, ".vrote"),
		"mkdir projects -p",
	)

	deployQueue.DeployQueue()
}
