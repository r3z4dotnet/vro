package git

import (
	"fmt"

	"github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/config"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/client"
	"github.com/go-git/go-git/v6/plumbing/transport/ssh"
	"github.com/go-git/go-git/v6/storage/memory"
)

// Gets the current SHA hash for a git repo
func GetSHA(gitRepoSSHLink string, gitBranch string, privateRepoDeployKey string) (string, error) {
	// generates public keys to access private repos
	publicKeys, err := ssh.NewPublicKeys("git", []byte(privateRepoDeployKey), "")
	if err != nil {
		return "", err
	}

	// Create remote with repo URL
	rem := git.NewRemote(memory.NewStorage(), &config.RemoteConfig{
		Name: "origin",
		URLs: []string{gitRepoSSHLink},
	})

	// Get references info
	refs, err := rem.List(
		&git.ListOptions{
			ClientOptions: []client.Option{client.WithSSHAuth(publicKeys)},
		},
	)
	if err != nil {
		return "", err
	}

	// Iterate through references to find the target branch
	targetRef := plumbing.NewBranchReferenceName(gitBranch).String()
	for _, ref := range refs {
		if string(ref.Name()) == targetRef {
			return ref.Hash().String(), nil
		}
	}

	return "", fmt.Errorf("branch %q not found", gitBranch)
}
