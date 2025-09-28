package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Service provides a JWT service.
type Service struct {
	secretKey         string
	accessTokenExp  time.Duration
	refreshTokenExp time.Duration
}

// NewService creates a new JWT service.
func NewService(secretKey string, accessTokenExp, refreshTokenExp time.Duration) *Service {
	return &Service{
		secretKey:         secretKey,
		accessTokenExp:  accessTokenExp,
		refreshTokenExp: refreshTokenExp,
	}
}

// GenerateTokens generates both an access and a refresh JWT for a given user ID.
func (s *Service) GenerateTokens(userID uuid.UUID) (string, string, error) {
	// Generate Access Token
	accessToken, err := s.generateAccessToken(userID)
	if err != nil {
		return "", "", err
	}

	// Generate Refresh Token
	refreshToken, err := s.generateRefreshToken(userID)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *Service) generateAccessToken(userID uuid.UUID) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(s.accessTokenExp).Unix(),
		"iat": time.Now().Unix(),
		"nbf": time.Now().Unix(),
		"type": "access",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(s.secretKey))
	if err != nil {
		return "", fmt.Errorf("failed to sign access token: %w", err)
	}

	return tokenString, nil
}

func (s *Service) generateRefreshToken(userID uuid.UUID) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(s.refreshTokenExp).Unix(),
		"iat": time.Now().Unix(),
		"nbf": time.Now().Unix(),
		"type": "refresh",
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(s.secretKey))
	if err != nil {
		return "", fmt.Errorf("failed to sign refresh token: %w", err)
	}

	return tokenString, nil
}

// ValidateToken validates a JWT and returns the user ID.
func (s *Service) ValidateToken(tokenString string) (uuid.UUID, string, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.secretKey), nil
	})

	if err != nil {
		return uuid.Nil, "", fmt.Errorf("failed to parse token: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userID, err := uuid.Parse(fmt.Sprintf("%v", claims["sub"]))
		if err != nil {
			return uuid.Nil, "", fmt.Errorf("failed to parse user ID from token: %w", err)
		}
		tokType := fmt.Sprintf("%v", claims["type"])
		return userID, tokType, nil
	}

	return uuid.Nil, "", fmt.Errorf("invalid token")
}
