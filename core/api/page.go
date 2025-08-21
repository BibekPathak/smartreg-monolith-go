package api

type Page[T any] struct {
	Content []T
	Size    uint
	Total   uint
	Number  uint
}

type Pageable struct {
	Page uint
	Size uint
}
