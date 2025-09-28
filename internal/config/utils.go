package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// Helper functions to read environment variables with default values
func getEnvAsString(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnv reads an environment variable or returns a default value
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvAsBool reads an environment variable as a boolean or returns a default value
func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

// getEnvAsSlice reads an environment variable as a slice of strings or returns a default value
func getEnvAsSlice(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {

		itens := strings.Split(value, ",")
		result := make([]string, len(itens))

		for i, item := range itens {
			result[i] = strings.TrimSpace(item)
		}

		return result
	}
	return defaultValue
}

// parseSize converts a size string (e.g., "10MB", "500KB") to its equivalent in bytes
func parseSize(sizeStr string) (int64, error) {
	sizeStr = strings.ToUpper(strings.TrimSpace(sizeStr))

	var multiplier int64 = 1
	var numberPart string

	switch {
	case strings.HasSuffix(sizeStr, "KB"):
		multiplier = 1024
		numberPart = strings.TrimSuffix(sizeStr, "KB")
	case strings.HasSuffix(sizeStr, "MB"):
		multiplier = 1024 * 1024
		numberPart = strings.TrimSuffix(sizeStr, "MB")
	case strings.HasSuffix(sizeStr, "GB"):
		multiplier = 1024 * 1024 * 1024
		numberPart = strings.TrimSuffix(sizeStr, "GB")
	default:
		numberPart = sizeStr
	}

	size, err := strconv.ParseInt(strings.TrimSpace(numberPart), 10, 64)
	if err != nil {
		return 0, err
	}

	return size * multiplier, nil
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if durationValue, err := time.ParseDuration(value); err == nil {
			return durationValue
		}
	}
	return defaultValue
}

// GetConfig returns the global configuration instance
func GetConfig() *Config {
	if AppConfig == nil {
		log.Fatal("Configuration not loaded. Call config.Load() first.")
	}
	return AppConfig
}

// GetDatabaseConfig returns database configuration from global config
func GetDatabaseConfig() DatabaseConfig {
	return GetConfig().Database
}

// GetRedisConfig returns Redis configuration from global config
func GetRedisConfig() RedisConfig {
	return GetConfig().Redis
}

// GetJWTConfig returns JWT configuration from global config
func GetJWTConfig() JWTConfig {
	return GetConfig().JWT
}

// GetServerConfig returns server configuration from global config
func GetServerConfig() ServerConfig {
	return GetConfig().Server
}

// Environment check helpers
func IsDevelopment() bool {
	return GetConfig().Environment == "development"
}

func IsProduction() bool {
	return GetConfig().Environment == "production"
}

func IsTest() bool {
	return GetConfig().Environment == "test"
}

// PrintConfig prints current configuration (useful for debugging)
func PrintConfig() {
	config := GetConfig()

	fmt.Printf("\n=== Configuration Summary ===\n")
	fmt.Printf("Environment: %s\n", config.Environment)
	fmt.Printf("Debug Mode: %t\n", config.Debug)
	fmt.Printf("\nServer:\n")
	fmt.Printf("  Port: %s\n", config.Server.Port)
	fmt.Printf("  Read Timeout: %s\n", config.Server.ReadTimeout)
	fmt.Printf("  Write Timeout: %s\n", config.Server.WriteTimeout)
	fmt.Printf("\nDatabase:\n")
	fmt.Printf("  Host: %s:%d\n", config.Database.Host, config.Database.Port)
	fmt.Printf("  Database: %s\n", config.Database.Name)
	fmt.Printf("  SSL Mode: %s\n", config.Database.SSLMode)
	fmt.Printf("  Max Connections: %d\n", config.Database.MaxOpenConns)
	fmt.Printf("\nRedis:\n")
	fmt.Printf("  Host: %s:%d\n", config.Redis.Host, config.Redis.Port)
	fmt.Printf("  Database: %d\n", config.Redis.DB)
	fmt.Printf("\nLogging:\n")
	fmt.Printf("  Level: %s\n", config.Log.Level)
	fmt.Printf("  Format: %s\n", config.Log.Format)
	fmt.Printf("\nFeatures:\n")
	fmt.Printf("  Rate Limiting: %t", config.RateLimit.Enabled)
	if config.RateLimit.Enabled {
		fmt.Printf(" (%d requests per %s)", config.RateLimit.Requests, config.RateLimit.Window)
	}
	fmt.Printf("\n  File Upload: max %s", formatSize(config.Upload.MaxSize))
	fmt.Printf("\n  CORS Origins: %v\n", config.CORS.AllowedOrigins)
	fmt.Printf("=============================\n\n")
}

// formatSize formats bytes back to human readable format
func formatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
