package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/thiagopinto/goauth/internal/config"
	"github.com/thiagopinto/goauth/internal/database"
	"github.com/thiagopinto/goauth/internal/handler"
	"github.com/thiagopinto/goauth/internal/repository"
	"github.com/thiagopinto/goauth/internal/router"
	"github.com/thiagopinto/goauth/internal/service"
	"github.com/thiagopinto/goauth/pkg/jwt"
)

// @title GoAuth API
// @version 1.0
// @description This is a sample authentication API built with Go.
// @termsOfService http://swagger.io/terms/
// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
// @host localhost:8080
// @BasePath /
func main() {
	// Carregar configuração
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Conectar ao banco de dados
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}()

	// Executar auto migrations
	if err := database.AutoMigrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Email service
	emailService := service.NewEmailService(&cfg.Email)

	// User dependencies
	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository, emailService)
	userHandler := handler.NewUserHandler(userService)

	// Auth dependencies
	jwtService := jwt.NewService(cfg.JWT.SecretKey, cfg.JWT.ExpireHours, cfg.JWT.RefreshExpireHours)
	authService := service.NewAuthService(userService, jwtService)
	authHandler := handler.NewAuthHandler(authService, userService)

	// Configurar servidor
	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router.NewRouter(userHandler, authHandler, jwtService, userService),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Canal para capturar sinais
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Iniciar servidor
	go func() {
		log.Printf("Server starting on port %s (environment: %s)",
			cfg.Server.Port, cfg.Environment)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Aguardar sinal de parada
	<-quit
	log.Println("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.Timeout)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
