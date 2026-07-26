package main

import (
	"tangled.org/sillyrez.tngl.sh/vrote/internal/db"
	"tangled.org/sillyrez.tngl.sh/vrote/internal/rounds"
)

func main() {
	db.Open()
	rounds.Start()
}
