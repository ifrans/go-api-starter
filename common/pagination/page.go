// Package pagination 定义请求和响应共用的分页约定。
package pagination

type Request struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
}

// Normalize 在 handler 边界填充缺省值，限制 page 以免偏移量溢出。
func (r *Request) Normalize() bool {
	if r.Page == 0 {
		r.Page = 1
	}
	if r.PageSize == 0 {
		r.PageSize = 20
	}
	return r.Page > 0 && r.Page <= 1000000 && r.PageSize > 0 && r.PageSize <= 100
}

type Result[T any] struct {
	Request
	Total int `json:"total"`
	List  []T `json:"list"`
}
