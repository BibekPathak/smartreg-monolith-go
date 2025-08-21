package response

type GenericResponse[T any] struct {
	Data       *T     `json:"data"`
	Total      uint   `json:"total"`
	TotalPages uint   `json:"totalPages"`
	PageNum    uint   `json:"pageNum"`
	Status     string `json:"status"`
	Message    string `json:"message"`
}
