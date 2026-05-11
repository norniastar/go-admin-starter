package input

type MenuPayload struct {
	ParentId   uint64
	Path       string
	Name       string
	Hidden     bool
	Component  string
	Sort       int64
	ActiveName string
	KeepAlive  bool
	Title      string
	Icon       string
}

type MenuCreateInput struct{ MenuPayload }
type MenuUpdateInput struct {
	Id uint64
	MenuPayload
}
type MenuDetailInput struct{ Id uint64 }
type MenuAuthorityInput struct{ AuthorityId uint64 }
type MenuSetAuthorityInput struct {
	AuthorityId uint64
	MenuIds     []uint64
}
