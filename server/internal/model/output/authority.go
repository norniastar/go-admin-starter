package output

type AuthorityDetailOutput struct {
	Authority Authority `json:"authority"`
}

type AuthorityListOutput = PageOutput[Authority]
