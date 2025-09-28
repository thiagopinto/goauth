package handler

import (
	"fmt"
	"log" // Added this line
	"net/http"
	"time"

	"github.com/thiagopinto/goauth/internal/config"
	"github.com/thiagopinto/goauth/internal/database"
)

// @Summary Health check
// @Description Check the health status of the application and its dependencies (e.g., database).
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} object "Application health status"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /health [get]
func HealthCheck(w http.ResponseWriter, r *http.Request) error {
	cfg := config.GetConfig()

	// Check database health
	dbStatus := "ok"
	if err := database.HealthCheck(); err != nil {
		dbStatus = "error: " + err.Error()
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := fmt.Sprintf(`{
		"status": "ok",
		"environment": "%s",
		"debug": %t,
		"timestamp": "%s",
		"database": "%s"
	}`, cfg.Environment, cfg.Debug, time.Now().Format(time.RFC3339), dbStatus)
	if _, err := w.Write([]byte(response)); err != nil {
		log.Printf("Error writing health check response: %v", err)
	}
	return nil
}
