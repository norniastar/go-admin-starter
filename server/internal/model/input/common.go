package input

type PageInput struct {
	Page     int `json:"page" v:"min:1#页码不能小于1"`
	PageSize int `json:"pageSize" v:"between:1,200#分页大小必须在1到200之间"`
}

func (in PageInput) Normalize() PageInput {
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.PageSize <= 0 {
		in.PageSize = 10
	}
	if in.PageSize > 200 {
		in.PageSize = 200
	}
	return in
}
