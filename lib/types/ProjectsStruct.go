package types

type ProjectsStruct struct {
	Name              string `json:"name"`
	Git               string `json:"git"`
	CurrentGitSHA     string `json:"currentGitSHA"`
	InstallCommand    string `json:"installCommand"`
	BuildCommand      string `json:"buildCommand"`
	BuildOutputFolder string `json:"buildOutputFolder"`
	Port              int    `json:"port"`
}