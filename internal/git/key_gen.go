package git

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"

	"golang.org/x/crypto/ssh"
)

// Generate key pair for git private repo usage
func KeyGen() (string, string, error) {
	// Gets private key
	pubKey, privKey, err := ed25519.GenerateKey(rand.Reader)
	privBytes, err := x509.MarshalPKCS8PrivateKey(privKey)
	privPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privBytes,
	})

	// Gets public key
	sshPubKey, err := ssh.NewPublicKey(pubKey)
	if err != nil {
		return "", "", err
	}
	pubSSH := ssh.MarshalAuthorizedKey(sshPubKey)

	return string(privPEM), string(pubSSH), nil
}
