package login

// LoginRequest represents the login request body
// swagger:model loginRequest
type LoginRequest struct {
	// Email address of the user
	// required: true
	// example: user@example.com
	Email string `json:"email"`

	// Password for the user account
	// required: true
	// example: password123
	Password string `json:"password"`

	// API token for authentication (optional)
	// example: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
	ApiToken string `json:"apiToken,omitempty"`
}