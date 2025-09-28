package middleware

import (
	"net/http"

	"github.com/thiagopinto/goauth/internal/apperror"
	"github.com/thiagopinto/goauth/internal/http/response"
)

// ErrorHandlerMiddleware catches errors from handlers and returns appropriate HTTP responses.
func ErrorHandlerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Create a new ResponseWriter that captures the status code
		rw := &response.ResponseWriterWithStatus{ResponseWriter: w}

		next.ServeHTTP(rw, r)

		// If an error was written, it means a handler explicitly called an error response.
		// If not, we check if there's an error in the request context (e.g., from a panic or deferred error).
		// Here you could potentially inspect r.Context() for errors
		// For now, we'll assume explicit error responses from handlers are sufficient.
	})
}

// HandleError is a helper function to be used by handlers to return errors.
// It checks the type of AppError and calls the appropriate response function.
func HandleError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	switch e := err.(type) {
	case *apperror.BadRequestError:
		response.BadRequest(w, e.Msg, nil)
	case *apperror.UnauthorizedError:
		response.Unauthorized(w, e.Msg)
	case *apperror.ForbiddenError:
		response.Forbidden(w, e.Msg)
	case *apperror.NotFoundError:
		response.NotFound(w, e.Msg)
	case *apperror.ConflictError:
		response.Conflict(w, e.Msg)
	case *apperror.ValidationError:
		response.ValidationErrors(w, e.ValidationErrors)
	case *apperror.InternalServerError:
		response.InternalServerError(w, e.Msg)
	default:
		response.InternalServerError(w, "An unexpected error occurred")
	}
}
