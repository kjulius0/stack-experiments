package main

// MagicLinkRequest represents the request to generate a magic link
type MagicLinkRequest struct {
	Email string `json:"email" example:"user@example.com" binding:"required,email"`
}

// MagicLinkResponse represents the response from magic link generation
type MagicLinkResponse struct {
	Message string `json:"message" example:"magic link sent to server logs (check console)"`
}

// VerifyTokenRequest represents the request to verify a magic link token
type VerifyTokenRequest struct {
	Token string `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." binding:"required"`
}

// UserResponse represents user information
type UserResponse struct {
	ID         string `json:"id" example:"user-123"`
	Email      string `json:"email" example:"user@example.com"`
	IsCustomer bool   `json:"isCustomer" example:"true"`
}

// VerifyTokenResponse represents the response from token verification
type VerifyTokenResponse struct {
	AccessToken string       `json:"access_token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	User        UserResponse `json:"user"`
}

// HealthResponse represents the health check response
type HealthResponse struct {
	Status string `json:"status" example:"healthy"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error" example:"Invalid request"`
}