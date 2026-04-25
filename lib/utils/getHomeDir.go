package utils

import "os"

var HomeDir string

func InitHomeDir() {
	dir, err := os.UserHomeDir()
	if err != nil {
		panic(err)
	}

	HomeDir = dir
}