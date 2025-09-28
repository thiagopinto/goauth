package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/thiagopinto/goauth/internal/entity"
	"github.com/thiagopinto/goauth/internal/http/response"
)

// AuthorizeMiddleware creates a middleware for role-based authorization.
func AuthorizeMiddleware(userService entity.UserService, requiredRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Dummy usage to prevent unused import error
			_ = context.Background()

			// Get userID from context (set by AuthMiddleware)
			userID, ok := r.Context().Value(UserIDKey).(uuid.UUID)
			if !ok {
				response.Unauthorized(w, "User not authenticated")
				return
			}

			// Get user from database
			user, err := userService.GetUserByID(userID)
			if err != nil {
				response.Unauthorized(w, "User not found")
				return
			}

			// Check if user has any of the required roles
			hasPermission := false
			for _, requiredRole := range requiredRoles {
				if user.HasRole(requiredRole) {
					hasPermission = true
					break
				}
			}

			if !hasPermission {
				response.Forbidden(w, "Insufficient permissions")
				return
			}

			// User is authorized, proceed to the next handler
			next.ServeHTTP(w, r)
		})
	}
}
