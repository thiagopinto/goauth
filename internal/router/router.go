package router

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"
	_ "github.com/thiagopinto/goauth/docs"

	"github.com/thiagopinto/goauth/internal/entity"
	"github.com/thiagopinto/goauth/internal/handler"
	"github.com/thiagopinto/goauth/internal/middleware"
	"github.com/thiagopinto/goauth/pkg/jwt"
)

// HandlerFunc is a custom handler type that returns an error.
type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

// makeHandler wraps our custom HandlerFunc with error handling.
func makeHandler(fn HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := fn(w, r)
		if err != nil {
			middleware.HandleError(w, err)
		}
	}
}

func NewRouter(userHandler *handler.UserHandler, authHandler *handler.AuthHandler, jwtService *jwt.Service, userService entity.UserService) http.Handler {
	router := http.NewServeMux()

	// Middlewares
	auth := middleware.AuthMiddleware(jwtService)
	adminAuth := middleware.AuthorizeMiddleware(userService, "admin")

	// Health check
	router.HandleFunc("GET /health", makeHandler(handler.HealthCheck))
	// Root path for API status (should be last to avoid conflicts)
	router.HandleFunc("/", makeHandler(handler.HealthCheck))

	// Swagger UI
	router.HandleFunc("GET /swagger/", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"), // The url pointing to API definition
		httpSwagger.DeepLinking(true),
		httpSwagger.DocExpansion("none"),
		httpSwagger.DomID("swagger-ui"),
	))

	// Auth routes
	router.HandleFunc("POST /login", makeHandler(authHandler.Login))
	router.HandleFunc("POST /refresh", makeHandler(authHandler.Refresh))
	router.HandleFunc("GET /verify-email", makeHandler(authHandler.VerifyEmail))
	router.HandleFunc("POST /forgot-password", makeHandler(authHandler.ForgotPassword))
	router.HandleFunc("POST /reset-password", makeHandler(authHandler.ResetPassword))

	// Protected routes (authenticated users)
	protectedRoutes := http.NewServeMux()
	protectedRoutes.HandleFunc("GET /api/v1/profile", makeHandler(userHandler.GetMyProfile))
	router.Handle("/api/v1/profile", auth(protectedRoutes))

	// Admin protected routes
	adminRoutes := http.NewServeMux()
	adminRoutes.HandleFunc("GET /api/v1/admin/users", makeHandler(userHandler.ListUsers)) // Example admin route
	router.Handle("GET /api/v1/admin/{path...}", auth(adminAuth(adminRoutes)))

	// User routes (public)
	router.HandleFunc("POST /users", makeHandler(userHandler.CreateUser))
	router.HandleFunc("GET /users", makeHandler(userHandler.ListUsers))
	router.HandleFunc("GET /users/{id}", makeHandler(userHandler.GetUser))
	router.HandleFunc("PUT /users/{id}", makeHandler(userHandler.UpdateUser))
	router.HandleFunc("DELETE /users/{id}", makeHandler(userHandler.DeleteUser))
	router.HandleFunc("GET /users/profile/{id}", makeHandler(userHandler.GetUserProfile))
	router.HandleFunc("PUT /users/profile/{id}", makeHandler(userHandler.UpdateUserProfile))
	router.HandleFunc("POST /users/{id}/change-password", makeHandler(userHandler.ChangePassword))
	router.HandleFunc("POST /users/bulk-action", makeHandler(userHandler.BulkUserAction))
	router.HandleFunc("POST /users/import", makeHandler(userHandler.ImportUsers))
	router.HandleFunc("GET /users/export", makeHandler(userHandler.ExportUsers))
	router.HandleFunc("GET /users/email/{email}", makeHandler(userHandler.GetUserByEmail))
	router.HandleFunc("GET /users/username/{username}", makeHandler(userHandler.GetUserByUsername))
	router.HandleFunc("GET /users/stats", makeHandler(userHandler.GetUserStats))

	// Apply global middlewares
	return middleware.CORS(middleware.Logging(middleware.JSON(middleware.ErrorHandlerMiddleware(router))))
}
