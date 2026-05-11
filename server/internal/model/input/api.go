package input

type ApiPayload struct {
	Path        string
	Description string
	ApiGroup    string
	Method      string
}

type ApiCreateInput struct{ ApiPayload }
type ApiUpdateInput struct {
	Id uint64
	ApiPayload
}
type ApiListInput struct {
	PageInput
	Path     string
	ApiGroup string
	Method   string
}
type ApiDetailInput struct{ Id uint64 }
type ApiDeleteByIdsInput struct{ Ids []uint64 }
