package jwt

import "github.com/google/uuid"

type JWTService interface {
	GenerateTokens(userID uuid.UUID) (string, string, error)
	ValidateToken(tokenString string) (uuid.UUID, string, error)
}
