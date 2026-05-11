package input

type IDInput struct{ Id uint64 }
type IDsInput struct{ Ids []uint64 }

type DictionaryInput struct {
	Id          uint64
	Name        string
	Type        string
	Status      int
	Description string
	PageInput
}

type DictionaryDetailInput struct {
	Id              uint64
	Label           string
	Value           int64
	Extend          string
	Status          int
	Sort            int64
	SysDictionaryId uint64
	Type            string
	PageInput
}

type ConfigInput struct {
	Id          uint64
	ConfigName  string
	ConfigKey   string
	ConfigValue string
	ConfigType  int
	Remark      string
	PageInput
}

type LogListInput struct {
	PageInput
	Path     string
	Method   string
	Username string
	Status   int
}

type PreferenceUpdateInput struct {
	ThemeMode   string
	SidebarMode string
	LayoutMode  string
}

type FileListInput struct {
	PageInput
	Name string
	Tag  string
}

type FileUploadInput struct {
	Tag string
}
