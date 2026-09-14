package deploy

import (
	"fmt"
	"log/slog"

	"tangled.org/sillyrez.tngl.sh/vrote/internal/db"
	"tangled.org/sillyrez.tngl.sh/vrote/internal/git"
)

// Process checks whether the remote SHA has changed for a project.
// If it has (or if this is the first deployment), it clones/pulls the repo,
// builds the Dockerfile inside it, stops the old container, and runs a new one.
func Process(deploymentInfo db.DeploymentInfoStruct) error {
	// 1. Fetch the latest remote SHA without cloning.
	latestSHA, err := git.GetSHA(
		deploymentInfo.GitRepoSSHLink,
		deploymentInfo.GitBranch,
		deploymentInfo.PrivateRepoDeployKey,
	)
	if err != nil {
		return fmt.Errorf("getting remote SHA: %w", err)
	}

	// 2. Nothing changed — skip.
	if latestSHA == deploymentInfo.LastSHA {
		slog.Info("No changes detected", "project", deploymentInfo.Name)
		return nil
	}

	slog.Info("Change detected, redeploying",
		"project", deploymentInfo.Name,
		"old_sha", deploymentInfo.LastSHA,
		"new_sha", latestSHA,
	)

	// 3. Clone or pull the repo into ./repos/<id>/
	repoDir := fmt.Sprintf("repos/%d", deploymentInfo.ID)
	if err := git.CloneOrPull(
		deploymentInfo.GitRepoSSHLink,
		deploymentInfo.GitBranch,
		deploymentInfo.PrivateRepoDeployKey,
		repoDir,
	); err != nil {
		return fmt.Errorf("clone/pull: %w", err)
	}

	// 4. Build the Docker image.
	imageTag := fmt.Sprintf("vrote-%d", deploymentInfo.ID)
	slog.Info("Building Docker image", "project", deploymentInfo.Name, "tag", imageTag)
	if err := Build(repoDir, imageTag); err != nil {
		return fmt.Errorf("build: %w", err)
	}

	// 5. Stop the old container if one is running.
	if deploymentInfo.ContainerID != "" {
		slog.Info("Stopping old container", "container_id", deploymentInfo.ContainerID)
		if err := Stop(deploymentInfo.ContainerID); err != nil {
			// Log but don't abort — the container may already be gone.
			slog.Warn("Failed to stop old container", "err", err)
		}
	}

	// 6. Run the new container.
	containerName := fmt.Sprintf("vrote-%d", deploymentInfo.ID)
	slog.Info("Starting new container", "project", deploymentInfo.Name, "name", containerName)
	containerID, err := Run(imageTag, containerName)
	if err != nil {
		return fmt.Errorf("run: %w", err)
	}

	// 7. Persist the new SHA and container ID.
	if err := UpdateDeployment(deploymentInfo.ID, latestSHA, containerID); err != nil {
		return fmt.Errorf("persisting deployment state: %w", err)
	}

	slog.Info("Deployment complete",
		"project", deploymentInfo.Name,
		"container_id", containerID,
	)
	return nil
}
