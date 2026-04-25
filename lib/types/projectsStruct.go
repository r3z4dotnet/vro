package types

type ProjectsJsonStruct struct {
	Projects []ProjectsStruct `json:"projects"`
}

type ProjectsStruct struct {
	Name              string `json:"name"`
	GitSource         string `json:"gitSource"`
	InstallCommand    string `json:"installCommand"`
	BuildCommand      string `json:"buildCommand"`
	StaticDeployment  bool   `json:"staticDeployment"`
	BuildOutputFolder string `json:"buildOutputFolder"`
	Port              int    `json:"port"`
	DeployCommand     string `json:"deployCommand"`
	AutoDeployRegex   string `json:"autoDeployRegex"`
}
