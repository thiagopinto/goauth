package service

import (
	"github.com/thiagopinto/goauth/internal/apperror"
	"github.com/thiagopinto/goauth/internal/entity"
	"github.com/thiagopinto/goauth/pkg/jwt"
)

// AuthService provides authentication services.
type AuthService struct {
	userService entity.UserService
	jwtService  jwt.JWTService
}

// NewAuthService creates a new AuthService.
func NewAuthService(userService entity.UserService, jwtService jwt.JWTService) *AuthService {
	return &AuthService{
		userService: userService,
		jwtService:  jwtService,
	}
}

// Login authenticates a user and returns an access and refresh JWT.
func (s *AuthService) Login(emailOrUsername, password string) (string, string, error) {
	user, err := s.userService.AuthenticateUser(emailOrUsername, password)
	if err != nil {
		return "", "", apperror.NewUnauthorized("authentication failed", err)
	}

	accessToken, refreshToken, err := s.jwtService.GenerateTokens(user.ID)
	if err != nil {
		return "", "", apperror.NewInternalServer("failed to generate tokens", err)
	}

	return accessToken, refreshToken, nil
}

// RefreshToken validates a refresh token and issues a new access token.
func (s *AuthService) RefreshToken(refreshTokenString string) (string, error) {
	userID, tokenType, err := s.jwtService.ValidateToken(refreshTokenString)
	if err != nil {
		return "", apperror.NewUnauthorized("invalid refresh token", err)
	}

	if tokenType != "refresh" {
		return "", apperror.NewUnauthorized("invalid token type", nil)
	}

	// Check if user exists and is active
	user, err := s.userService.GetUserByID(userID)
	if err != nil {
		return "", apperror.NewUnauthorized("user not found", err)
	}
	if !user.IsActive {
		return "", apperror.NewUnauthorized("user is inactive", nil)
	}

	accessToken, _, err := s.jwtService.GenerateTokens(user.ID)
	if err != nil {
		return "", apperror.NewInternalServer("failed to generate new access token", err)
	}

	return accessToken, nil
}
