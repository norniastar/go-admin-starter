package output

type Api struct {
	Id          uint64 `json:"id"`
	Path        string `json:"path"`
	Description string `json:"description"`
	ApiGroup    string `json:"apiGroup"`
	Method      string `json:"method"`
}

type ApiCreateOutput struct {
	Id uint64 `json:"id"`
}
type ApiDetailOutput struct {
	Api Api `json:"api"`
}
type ApiListOutput = PageOutput[Api]
type ApiAllOutput struct {
	List []Api `json:"list"`
}
