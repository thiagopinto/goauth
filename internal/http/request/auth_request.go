package request

import "github.com/go-playground/validator/v10"

// LoginRequest represents a login request.
type LoginRequest struct {
	EmailOrUsername string `json:"email_or_username" validate:"required"`
	Password        string `json:"password" validate:"required"`
}

// RefreshRequest represents a refresh token request.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// Validate validates the LoginRequest.
func (r *LoginRequest) Validate() error {
	validate := validator.New()
	return validate.Struct(r)
}

// Validate validates the RefreshRequest.
func (r *RefreshRequest) Validate() error {
	validate := validator.New()
	return validate.Struct(r)
}