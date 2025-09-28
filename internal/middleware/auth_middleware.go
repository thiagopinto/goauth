package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/thiagopinto/goauth/pkg/jwt"
	"github.com/thiagopinto/goauth/internal/http/response"
)

// AuthMiddleware creates a middleware for JWT authentication.
func AuthMiddleware(jwtService jwt.JWTService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.Unauthorized(w, "Authorization header is missing")
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				response.Unauthorized(w, "Authorization header format must be Bearer {token}")
				return
			}

			tokenString := parts[1]

			userID, tokenType, err := jwtService.ValidateToken(tokenString)
			if err != nil {
				response.Unauthorized(w, "Invalid token")
				return
			}

			if tokenType != "access" {
				response.Unauthorized(w, "Invalid token type")
				return
			}

			// Add user ID to the context
			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
