package response

type GenericResponse[T any] struct {
	Data    *T     `json:"data"`
	Total   uint   `json:"total"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

type GenericResponsePage[T any] struct {
	Status     string `json:"status,omitempty"`
	Message    string `json:"message,omitempty"`
	Total      uint   `json:"total,omitempty"`
	Data       []T    `json:"data,omitempty"`
	TotalPages uint   `json:"totalPages,omitempty"`
	PageNum    uint   `json:"pageNum,omitempty"`
}
