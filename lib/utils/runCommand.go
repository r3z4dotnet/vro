package utils

import (
	"fmt"
	"os/exec"
	"runtime"
)

func RunCommand(folder string, command string) (string, error) {
	var cmd *exec.Cmd

	fmt.Println(folder)
	fmt.Println(command)

	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/C", command)
	} else {
		cmd = exec.Command("sh", "-c", command)
	}

	cmd.Dir = folder

	output, err := cmd.CombinedOutput()
	if err != nil {
		panic(err)
	}

	return string(output), err
}
