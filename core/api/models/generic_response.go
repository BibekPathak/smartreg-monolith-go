package models

type GenericResponse[T any] struct {
	Data       *T
	Total      uint
	TotalPages uint
	PageNum    uint
	Status     string
	Message    string
}
