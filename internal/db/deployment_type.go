package db

// Deployment info struct
type DeploymentInfoStruct struct {
	ID                   int
	Name                 string
	GitRepoSSHLink       string
	GitBranch            string
	PrivateRepoDeployKey string
	LastSHA              string
	ContainerID          string
}
