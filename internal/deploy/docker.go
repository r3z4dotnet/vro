package deploy

import (
	"fmt"
	"os/exec"
	"strings"
)

// Build builds a Docker image from dir and tags it with imageTag.
func Build(dir, imageTag string) error {
	cmd := exec.Command("docker", "build", "-t", imageTag, dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("docker build failed: %w\n%s", err, out)
	}
	return nil
}

// Run starts a detached container from imageTag, names it containerName,
// and returns the container ID.
func Run(imageTag, containerName string) (string, error) {
	// Remove any existing stopped container with the same name first.
	_ = exec.Command("docker", "rm", "-f", containerName).Run()

	cmd := exec.Command("docker", "run", "-d", "--name", containerName, imageTag)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("docker run failed: %w\n%s", err, out)
	}
	// Output is the full container ID followed by a newline.
	containerID := strings.TrimSpace(string(out))
	return containerID, nil
}

// Stop stops and removes a running container by its ID.
// Errors are ignored if the container no longer exists.
func Stop(containerID string) error {
	if containerID == "" {
		return nil
	}
	stopCmd := exec.Command("docker", "stop", containerID)
	if out, err := stopCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("docker stop failed: %w\n%s", err, out)
	}
	rmCmd := exec.Command("docker", "rm", containerID)
	if out, err := rmCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("docker rm failed: %w\n%s", err, out)
	}
	return nil
}
