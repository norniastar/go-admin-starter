package output

type LoginOutput struct {
	AccessToken string `json:"accessToken"`
}

type CurrentUser struct {
	Id          uint64 `json:"id"`
	Uuid        string `json:"uuid"`
	Username    string `json:"username"`
	NickName    string `json:"nickName"`
	HeaderImg   string `json:"headerImg"`
	AuthorityId uint64 `json:"authorityId"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	Enable      int64  `json:"enable"`
}

type Authority struct {
	AuthorityId   uint64 `json:"authorityId"`
	AuthorityName string `json:"authorityName"`
	ParentId      uint64 `json:"parentId"`
	DefaultRouter string `json:"defaultRouter"`
}

type UserPreference struct {
	ThemeMode   string `json:"themeMode"`
	SidebarMode string `json:"sidebarMode"`
	LayoutMode  string `json:"layoutMode"`
}

type UserInfoOutput struct {
	User        CurrentUser    `json:"user"`
	Authorities []Authority    `json:"authorities"`
	Preferences UserPreference `json:"preferences"`
}

type MenuMeta struct {
	Title     string `json:"title"`
	Icon      string `json:"icon"`
	KeepAlive bool   `json:"keepAlive"`
}

type MenuNode struct {
	Id         uint64     `json:"id"`
	ParentId   uint64     `json:"parentId"`
	Path       string     `json:"path"`
	Name       string     `json:"name"`
	Hidden     bool       `json:"hidden"`
	Component  string     `json:"component"`
	Sort       int64      `json:"sort"`
	ActiveName string     `json:"activeName"`
	Meta       MenuMeta   `json:"meta"`
	Children   []MenuNode `json:"children"`
}

type MenusOutput struct {
	Menus []MenuNode `json:"menus"`
}
