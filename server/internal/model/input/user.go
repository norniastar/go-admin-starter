package input

type UserCreateInput struct {
	Username     string
	Password     string
	NickName     string
	HeaderImg    string
	AuthorityId  uint64
	AuthorityIds []uint64
	Phone        string
	Email        string
	Enable       int64
}

type UserListInput struct {
	PageInput
	Username string
	NickName string
	Enable   int64
}

type UserDetailInput struct {
	Id uint64
}

type UserUpdateInput struct {
	Id          uint64
	Username    string
	NickName    string
	HeaderImg   string
	AuthorityId uint64
	Phone       string
	Email       string
	Enable      int64
}

type UserSetAuthoritiesInput struct {
	Id           uint64
	AuthorityId  uint64
	AuthorityIds []uint64
}

type UserChangePasswordInput struct {
	Id       uint64
	Password string
}

type UserUpdateStatusInput struct {
	Id     uint64
	Enable int64
}
