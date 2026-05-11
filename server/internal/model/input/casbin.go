package input

type CasbinPolicyPath struct {
	Path   string
	Method string
}

type CasbinGetPolicyPathsInput struct {
	AuthorityId uint64
}

type CasbinUpdatePoliciesInput struct {
	AuthorityId uint64
	Paths       []CasbinPolicyPath
}
