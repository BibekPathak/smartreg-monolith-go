package models

type Page[T any] struct {
	Content *T
	Limit   uint
	Size    uint
	Total   uint
	Number  uint
}

type Pageable struct {
	Limit uint
	Size  uint
}
