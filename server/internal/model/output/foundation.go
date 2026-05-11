package output

type RowsOutput[T any] struct {
	List     []T `json:"list"`
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

type EntityOutput[T any] struct {
	Item T `json:"item"`
}
