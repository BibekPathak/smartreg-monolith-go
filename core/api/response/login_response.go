package response

type LoginResponse struct {
	Token      string `json:"token"`
	ExpiryTime string `json:"expiryTime"`
	Status     string `json:"status"`
	Message    string `json:"message"`
}
