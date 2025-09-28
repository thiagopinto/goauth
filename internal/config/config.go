package config

import (
	"fmt"
	"log"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
)

var AppConfig *Config

// loadServerConfig loads server configuration with defaults
func loadServerConfig(config *Config) {
	config.Server = ServerConfig{
		Port:         getEnvAsString("PORT", "8080"),
		Timeout:      getEnvAsDuration("SERVER_TIMEOUT", 30*time.Second),
		ReadTimeout:  getEnvAsDuration("READ_TIMEOUT", 10*time.Second),
		WriteTimeout: getEnvAsDuration("WRITE_TIMEOUT", 10*time.Second),
		IdleTimeout:  getEnvAsDuration("IDLE_TIMEOUT", 60*time.Second),
	}
}

// loadDatabaseConfig loads database configuration with defaults
func loadDatabaseConfig(config *Config) {
	config.Database = DatabaseConfig{
		Host:            getEnvAsString("DB_HOST", "localhost"),
		Port:            getEnvAsInt("DB_PORT", 5432),
		User:            getEnvAsString("DB_USER", "postgres"),
		Password:        getEnvAsString("DB_PASSWORD", "postgres"),
		Name:            getEnvAsString("DB_NAME", "myapi"),
		SSLMode:         getEnvAsString("DB_SSL_MODE", "disable"),
		MaxOpenConns:    getEnvAsInt("DB_MAX_OPEN_CONNS", 25),
		MaxIdleConns:    getEnvAsInt("DB_MAX_IDLE_CONNS", 10),
		ConnMaxLifetime: getEnvAsDuration("DB_CONN_MAX_LIFETIME", 5*time.Minute),
		ConnMaxIdleTime: getEnvAsDuration("DB_CONN_MAX_IDLE_TIME", 30*time.Minute),
	}
}

// loadRedisConfig loads Redis configuration with defaults
func loadRedisConfig(config *Config) {
	config.Redis = RedisConfig{
		Host:       getEnvAsString("REDIS_HOST", "localhost"),
		Port:       getEnvAsInt("REDIS_PORT", 6379),
		Password:   getEnvAsString("REDIS_PASSWORD", ""),
		DB:         getEnvAsInt("REDIS_DB", 0),
		MaxRetries: getEnvAsInt("REDIS_MAX_RETRIES", 3),
		PoolSize:   getEnvAsInt("REDIS_POOL_SIZE", 10),
	}
}

// loadJWTConfig loads JWT configuration - JWT_SECRET é obrigatório em produção!
func loadJWTConfig(config *Config) error {
	secret := getEnvAsString("JWT_SECRET", "")

	// Em desenvolvimento, usar secret padrão com aviso
	if secret == "" {
		if config.Environment == "development" {
			secret = "development-only-secret-key-change-in-production-min-32-chars"
			log.Println("⚠️  WARNING: Using default JWT secret for development. Set JWT_SECRET for production!")
		} else {
			return fmt.Errorf("JWT_SECRET is required in %s environment", config.Environment)
		}
	}

	expireHours := getEnvAsInt("JWT_EXPIRE_HOURS", 24)
	refreshExpireHours := getEnvAsInt("JWT_REFRESH_EXPIRE_HOURS", 168) // 7 dias

	config.JWT = JWTConfig{
		SecretKey:          secret,
		ExpireHours:        time.Duration(expireHours) * time.Hour,
		RefreshExpireHours: time.Duration(refreshExpireHours) * time.Hour,
	}

	return nil
}

// loadLogConfig loads logging configuration with intelligent defaults
func loadLogConfig(config *Config) {
	// Default log level baseado no ambiente
	defaultLevel := "info"
	if config.Environment == "development" {
		defaultLevel = "debug"
	}

	config.Log = LogConfig{
		Level:  getEnvAsString("LOG_LEVEL", defaultLevel),
		Format: getEnvAsString("LOG_FORMAT", "text"),
		Output: getEnvAsString("LOG_OUTPUT", "stdout"),
	}
}

// loadCORSConfig loads CORS configuration with environment-aware defaults
func loadCORSConfig(config *Config) {
	// Em desenvolvimento, permitir tudo por padrão
	defaultOrigins := []string{"*"}
	if config.Environment == "production" {
		// Em produção, forçar definir origens específicas
		defaultOrigins = []string{}
	}

	config.CORS = CORSConfig{
		AllowedOrigins:   getEnvAsSlice("CORS_ALLOWED_ORIGINS", defaultOrigins),
		AllowedMethods:   getEnvAsSlice("CORS_ALLOWED_METHODS", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		AllowedHeaders:   getEnvAsSlice("CORS_ALLOWED_HEADERS", []string{"Content-Type", "Authorization"}),
		AllowCredentials: getEnvAsBool("CORS_ALLOW_CREDENTIALS", false),
	}
}

// loadEmailConfig loads email configuration with environment-aware defaults
func loadEmailConfig(config *Config) {
	defaultSMTPHost := "localhost"
	defaultSMTPPort := 1025 // MailHog para desenvolvimento
	defaultFrom := "noreply@localhost"

	if config.Environment == "production" {
		defaultSMTPPort = 587 // Porta padrão SMTP produção
		defaultFrom = "noreply@example.com"
	}

	config.Email = EmailConfig{
		Host:     getEnvAsString("SMTP_HOST", defaultSMTPHost),
		Port:     getEnvAsInt("SMTP_PORT", defaultSMTPPort),
		User:     getEnvAsString("SMTP_USER", ""),
		Password: getEnvAsString("SMTP_PASSWORD", ""),
		From:     getEnvAsString("SMTP_FROM", defaultFrom),
	}
}

// loadUploadConfig loads file upload configuration with defaults
func loadUploadConfig(config *Config) {
	maxSizeStr := getEnvAsString("UPLOAD_MAX_SIZE", "10MB")
	maxSize, err := parseSize(maxSizeStr)
	if err != nil {
		log.Printf("Invalid UPLOAD_MAX_SIZE '%s', using default 10MB", maxSizeStr)
		maxSize = 10 * 1024 * 1024 // 10MB default
	}

	config.Upload = UploadConfig{
		MaxSize:      maxSize,
		Path:         getEnvAsString("UPLOAD_PATH", "./uploads"),
		AllowedTypes: getEnvAsSlice("UPLOAD_ALLOWED_TYPES", []string{"jpg", "jpeg", "png", "pdf"}),
	}
}

// loadRateLimitConfig loads rate limiting with environment-aware defaults
func loadRateLimitConfig(config *Config) {
	defaultEnabled := false
	defaultRequests := 100

	if config.Environment == "production" {
		defaultEnabled = true // Rate limit em produção por padrão
		defaultRequests = 60  // Mais restritivo em produção
	}

	config.RateLimit = RateLimitConfig{
		Enabled:  getEnvAsBool("RATE_LIMIT_ENABLED", defaultEnabled),
		Requests: getEnvAsInt("RATE_LIMIT_REQUESTS", defaultRequests),
		Window:   getEnvAsDuration("RATE_LIMIT_WINDOW", time.Hour),
	}
}

// validateCriticalConfig validates only critical configurations that can't have defaults
func validateCriticalConfig(config *Config) error {
	validate := validator.New()

	// Validar JWT em produção
	if config.Environment == "production" {
		if err := validate.Struct(config.JWT); err != nil {
			return fmt.Errorf("JWT configuration invalid: %w", err)
		}
	}

	// Validar CORS em produção (não pode ser *)
	if config.Environment == "production" {
		if len(config.CORS.AllowedOrigins) == 0 ||
			(len(config.CORS.AllowedOrigins) == 1 && config.CORS.AllowedOrigins[0] == "*") {
			log.Println("⚠️  WARNING: CORS_ALLOWED_ORIGINS should be set to specific domains in production")
		}
	}

	return nil
}

// LoadConfig loads the configuration from a file or environment variables
func LoadConfig() (*Config, error) {

	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	config := &Config{}

	// Load basic environment settings
	config.Environment = getEnvAsString("APP_ENV", "development")
	config.Debug = getEnvAsBool("APP_DEBUG", config.Environment == "development")

	// Load all configurations with intelligent defaults
	loadServerConfig(config)
	loadDatabaseConfig(config)
	loadRedisConfig(config)
	loadLogConfig(config)
	loadCORSConfig(config)
	loadEmailConfig(config)
	loadUploadConfig(config)
	loadRateLimitConfig(config)

	// Load JWT config (can fail in production if no secret)
	if err := loadJWTConfig(config); err != nil {
		return nil, fmt.Errorf("failed to load JWT config: %w", err)
	}

	// Validate only critical configurations
	if err := validateCriticalConfig(config); err != nil {
		return nil, fmt.Errorf("critical configuration validation failed: %w", err)
	}

	// Set global config
	AppConfig = config

	log.Printf("Configuration loaded successfully for environment: %s (port: %s)",
		config.Environment, config.Server.Port)

	return config, nil
}
