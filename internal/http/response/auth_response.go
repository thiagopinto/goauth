package response

import (
	"net/http"
)

// LoginResponse represents the response structure for a successful login.
type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// RefreshTokenResponse represents the response structure for a successful token refresh.
type RefreshTokenResponse struct {
	AccessToken string `json:"access_token"`
}

// LoginSuccess sends a success response with a JWT token.
func LoginSuccess(w http.ResponseWriter, token string) {
	Success(w, "Login successful", map[string]string{"token": token})
}
