package main

import (
	"tangled.org/sillyrez.tngl.sh/vrote/modules/db"
	"tangled.org/sillyrez.tngl.sh/vrote/modules/log"
)

func main() {
	log.Log("乁( •_•)ㄏ Hello World!")

	db.LoadDB()

	// cycle.InitCycle()

	// api.ExposeAPI()
}
