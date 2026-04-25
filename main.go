package main

import (
	"fmt"

	"tangled.org/sillyrez.tngl.sh/vrote/lib/deployQueue"
	"tangled.org/sillyrez.tngl.sh/vrote/lib/utils"
)

func main() {
	fmt.Println("\n乁( •_•)ㄏ Hi there… I’m thankfully not a figment of your imagination, I’m real and working!")

	utils.InitHomeDir()
	deployQueue.DeployQueue()
}
