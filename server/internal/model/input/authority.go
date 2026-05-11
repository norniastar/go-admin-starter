package input

type AuthorityCreateInput struct {
	AuthorityId   uint64
	AuthorityName string
	ParentId      uint64
	DefaultRouter string
}

type AuthorityListInput struct {
	PageInput
	AuthorityName string
}

type AuthorityDetailInput struct {
	AuthorityId uint64
}

type AuthorityUpdateInput struct {
	AuthorityId   uint64
	AuthorityName string
	ParentId      uint64
	DefaultRouter string
}

type AuthorityDeleteInput struct {
	AuthorityId uint64
}

type AuthorityCopyInput struct {
	SourceAuthorityId uint64
	AuthorityId       uint64
	AuthorityName     string
}
