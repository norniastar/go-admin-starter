package output

type MenuDetailOutput struct {
	Menu MenuNode `json:"menu"`
}
type MenuListOutput struct {
	List []MenuNode `json:"list"`
}
type MenuTreeOutput struct {
	Tree []MenuNode `json:"tree"`
}
type MenuCreateOutput struct {
	Id uint64 `json:"id"`
}
type MenuAuthorityOutput struct {
	MenuIds []uint64 `json:"menuIds"`
}
