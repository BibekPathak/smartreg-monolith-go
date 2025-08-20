package response

type GenericResponse[T any] struct {
	Data       *T     `json:"data"`
	Total      uint   `json:"total"`
	TotalPages uint   `json:"totalPages"`
	PageNum    uint   `json:"pageNum"`
	Status     string `json:"status"`
	Message    string `json:"message"`
}

type GenericResponsePage[T any] struct {
	Status     string `json:"status,omitempty"`
	Message    string `json:"message,omitempty"`
	Total      int64  `json:"total,omitempty"`
	Data       []T    `json:"data,omitempty"`
	TotalPages int    `json:"totalPages,omitempty"`
	PageNum    int    `json:"pageNum,omitempty"`
}
