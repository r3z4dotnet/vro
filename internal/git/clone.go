package git

import (
	"os"

	gogit "github.com/go-git/go-git/v6"
	"github.com/go-git/go-git/v6/plumbing"
	"github.com/go-git/go-git/v6/plumbing/client"
	"github.com/go-git/go-git/v6/plumbing/transport/ssh"
)

// CloneOrPull clones repoURL into destDir on the first call and does a
// fast-forward pull on subsequent calls.  Pass an empty deployKey for
// unauthenticated (HTTPS) repos.
func CloneOrPull(repoURL, branch, deployKey, destDir string) error {
	var clientOpts []client.Option

	if deployKey != "" {
		publicKeys, err := ssh.NewPublicKeys("git", []byte(deployKey), "")
		if err != nil {
			return err
		}
		clientOpts = append(clientOpts, client.WithSSHAuth(publicKeys))
	}

	branchRef := plumbing.NewBranchReferenceName(branch)

	// If destination directory doesn't exist, clone fresh.
	if _, err := os.Stat(destDir); os.IsNotExist(err) {
		_, err = gogit.PlainClone(destDir, &gogit.CloneOptions{
			URL:           repoURL,
			ReferenceName: branchRef,
			SingleBranch:  true,
			ClientOptions: clientOpts,
		})
		return err
	}

	// Otherwise open and pull.
	repo, err := gogit.PlainOpen(destDir)
	if err != nil {
		return err
	}

	wt, err := repo.Worktree()
	if err != nil {
		return err
	}

	err = wt.Pull(&gogit.PullOptions{
		RemoteName:    "origin",
		ReferenceName: branchRef,
		SingleBranch:  true,
		ClientOptions: clientOpts,
	})
	if err != nil && err != gogit.NoErrAlreadyUpToDate {
		return err
	}
	return nil
}
