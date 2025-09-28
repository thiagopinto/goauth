package handler

import (
	"encoding/json"
	"net/http"

	"github.com/thiagopinto/goauth/internal/apperror"
	"github.com/thiagopinto/goauth/internal/entity"
	"github.com/thiagopinto/goauth/internal/http/request"
	"github.com/thiagopinto/goauth/internal/http/response"
	"github.com/thiagopinto/goauth/internal/service"
)

// AuthHandler handles authentication requests.
type AuthHandler struct {
	authService *service.AuthService
	userService entity.UserService
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(authService *service.AuthService, userService entity.UserService) *AuthHandler {
	return &AuthHandler{authService: authService, userService: userService}
}

// Login handles POST /login requests.
// @Summary User login
// @Description Authenticate user and return access and refresh tokens.
// @Tags auth
// @Accept json
// @Produce json
// @Param credentials body request.LoginRequest true "Login credentials"
// @Success 200 {object} response.LoginResponse "Login successful"
// @Failure 400 {object} apperror.ErrorResponse "Invalid request"
// @Failure 401 {object} apperror.ErrorResponse "Invalid credentials"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) error {
	var req request.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return apperror.NewBadRequest("Invalid JSON format", err)
	}

	if err := req.Validate(); err != nil {
		return apperror.NewValidation("Validation failed", nil, err)
	}

	accessToken, refreshToken, err := h.authService.Login(req.EmailOrUsername, req.Password)
	if err != nil {
		return err // Service layer already returns AppError
	}

	response.Success(w, "Login successful", response.LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
	return nil
}

// Refresh handles POST /refresh requests.
// @Summary Refresh access token
// @Description Refresh an expired access token using a refresh token.
// @Tags auth
// @Accept json
// @Produce json
// @Param refreshToken body request.RefreshRequest true "Refresh token"
// @Success 200 {object} response.RefreshTokenResponse "Token refreshed successfully"
// @Failure 400 {object} apperror.ErrorResponse "Invalid request"
// @Failure 401 {object} apperror.ErrorResponse "Invalid or expired refresh token"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /refresh [post]
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) error {
	var req request.RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return apperror.NewBadRequest("Invalid JSON format", err)
	}

	if err := req.Validate(); err != nil {
		return apperror.NewValidation("Validation failed", nil, err)
	}

	accessToken, err := h.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		return err // Service layer already returns AppError
	}

	response.Success(w, "Token refreshed successfully", response.RefreshTokenResponse{AccessToken: accessToken})
	return nil
}

// VerifyEmail handles GET /verify-email requests.
// @Summary Verify user email
// @Description Verify a user's email address using a token sent to their email.
// @Tags auth
// @Accept json
// @Produce json
// @Param token query string true "Email verification token"
// @Success 200 {object} response.SuccessResponse "Email verified successfully"
// @Failure 400 {object} apperror.ErrorResponse "Verification token is missing or invalid"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /verify-email [get]
func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) error {
	token := r.URL.Query().Get("token")
	if token == "" {
		return apperror.NewBadRequest("Verification token is missing", nil)
	}

	user, err := h.userService.VerifyEmail(token)
	if err != nil {
		return err // Service layer already returns AppError
	}

	response.Success(w, "Email verified successfully", map[string]string{"email": user.Email})
	return nil
}

// ForgotPassword handles POST /forgot-password requests.
// @Summary Request password reset
// @Description Send a password reset email to the user.
// @Tags auth
// @Accept json
// @Produce json
// @Param email body request.ForgotPasswordRequest true "Email for password reset"
// @Success 200 {object} response.SuccessResponse "Password reset email sent if user exists"
// @Failure 400 {object} apperror.ErrorResponse "Invalid request"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /forgot-password [post]
func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) error {
	var req request.ForgotPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return apperror.NewBadRequest("Invalid JSON format", err)
	}

	if err := req.Validate(); err != nil {
		return apperror.NewValidation("Validation failed", nil, err)
	}

	if err := h.userService.RequestPasswordReset(req.Email); err != nil {
		return err // Service layer already returns AppError
	}

	response.Success(w, "Password reset email sent if user exists", nil)
	return nil
}

// ResetPassword handles POST /reset-password requests.
// @Summary Reset user password
// @Description Reset user password using a valid reset token.
// @Tags auth
// @Accept json
// @Produce json
// @Param resetRequest body request.ResetPasswordRequest true "Password reset request"
// @Success 200 {object} response.SuccessResponse "Password reset successfully"
// @Failure 400 {object} apperror.ErrorResponse "Invalid request or token"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /reset-password [post]
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) error {
	var req request.ResetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return apperror.NewBadRequest("Invalid JSON format", err)
	}

	if err := req.Validate(); err != nil {
		return apperror.NewValidation("Validation failed", nil, err)
	}

	if err := h.userService.ResetPassword(req.Token, req.NewPassword); err != nil {
		return err // Service layer already returns AppError
	}

	response.Success(w, "Password reset successfully", nil)
	return nil
}
