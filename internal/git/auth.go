package git

import (
	"log"

	"github.com/go-git/go-git/v5/plumbing/transport/ssh"
)

func auth(privateKey string) *ssh.PublicKeys {
	
	
	
	auth, err := ssh.NewPublicKeysFromFile("git", "./ee/", "")
	if err != nil {
		log.Fatalf("Failed to load SSH key: %v", err)
	}


	auth.HostKeyCallback = ssh.InsecureIgnoreHostKey()

}
