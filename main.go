package main

import (
	"tangled.org/sillyrez.tngl.sh/vrote/modules/db"
	"tangled.org/sillyrez.tngl.sh/vrote/modules/log"
)

func main() {
	log.Log("Hello World!")

	db.LoadDB()
}
