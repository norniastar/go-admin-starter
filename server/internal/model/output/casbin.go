package output

type CasbinPolicyPath struct {
	Path   string `json:"path"`
	Method string `json:"method"`
}

type CasbinPolicyPathsOutput struct {
	Paths []CasbinPolicyPath `json:"paths"`
}
