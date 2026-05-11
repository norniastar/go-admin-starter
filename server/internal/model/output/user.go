package output

type User struct {
	Id           uint64      `json:"id"`
	Uuid         string      `json:"uuid"`
	Username     string      `json:"username"`
	NickName     string      `json:"nickName"`
	HeaderImg    string      `json:"headerImg"`
	AuthorityId  uint64      `json:"authorityId"`
	AuthorityIds []uint64    `json:"authorityIds,omitempty"`
	Authorities  []Authority `json:"authorities,omitempty"`
	Phone        string      `json:"phone"`
	Email        string      `json:"email"`
	Enable       int64       `json:"enable"`
}

type UserCreateOutput struct {
	Id uint64 `json:"id"`
}

type UserDetailOutput struct {
	User User `json:"user"`
}

type UserListOutput = PageOutput[User]
