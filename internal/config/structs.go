package config

import (
	"fmt"
	"time"
)

// ServerConfig holds the server-related configuration
type ServerConfig struct {
	Port         string        `json:"port"`
	Timeout      time.Duration `json:"timeout"`
	ReadTimeout  time.Duration `json:"read_timeout"`
	WriteTimeout time.Duration `json:"write_timeout"`
	IdleTimeout  time.Duration `json:"idle_timeout"`
}

// DatabaseConfig holds the database-related configuration
type DatabaseConfig struct {
	Host            string        `json:"host"`
	Port            int           `json:"port"`
	User            string        `json:"user"`
	Password        string        `json:"password"`
	Name            string        `json:"name"`
	SSLMode         string        `json:"ssl_mode"`
	MaxOpenConns    int           `json:"max_open_conns"`
	MaxIdleConns    int           `json:"max_idle_conns"`
	ConnMaxLifetime time.Duration `json:"conn_max_lifetime"`
	ConnMaxIdleTime time.Duration `json:"conn_max_idle_time"`
}

// DSN returns the database connection string
func (db DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		db.Host, db.Port, db.User, db.Password, db.Name, db.SSLMode,
	)
}

// RedisConfig holds the Redis-related configuration
type RedisConfig struct {
	Host       string `json:"host"`
	Port       int    `json:"port"`
	Password   string `json:"password"`
	DB         int    `json:"db"`
	MaxRetries int    `json:"max_retries"`
	PoolSize   int    `json:"pool_size"`
}

// Address returns Redis address in host:port format
func (r RedisConfig) Address() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

// JWTConfig holds the JWT-related configuration
type JWTConfig struct {
	SecretKey          string        `json:"secret_key"`
	ExpireHours        time.Duration `json:"expire_hours"`
	RefreshExpireHours time.Duration `json:"refresh_hours"`
}

// LogConfig holds the logging-related configuration
type LogConfig struct {
	Level  string `json:"level"`
	Format string `json:"format"`
	Output string `json:"output"`
}

// CORSConfig holds the CORS-related configuration
type CORSConfig struct {
	AllowedOrigins   []string `json:"allowed_origins"`
	AllowedMethods   []string `json:"allowed_methods"`
	AllowedHeaders   []string `json:"allowed_headers"`
	AllowCredentials bool     `json:"allow_credentials"`
}

// EmailConfig holds the email-related configuration
type EmailConfig struct {
	Host     string `json:"host"`
	Port     int    `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	From     string `json:"from"`
}

// UploadConfig holds the file upload-related configuration
type UploadConfig struct {
	MaxSize      int64    `json:"max_size"`
	Path         string   `json:"path"`
	AllowedTypes []string `json:"allowed_types"`
}

// RateLimitConfig holds the rate limiting configuration
type RateLimitConfig struct {
	Enabled  bool          `json:"enabled"`
	Requests int           `json:"requests"`
	Window   time.Duration `json:"window"`
}

// Config is the main configuration struct that holds all other configurations
type Config struct {
	Server    ServerConfig    `json:"server"`
	Database  DatabaseConfig  `json:"database"`
	Redis     RedisConfig     `json:"redis"`
	JWT       JWTConfig       `json:"jwt"`
	Log       LogConfig       `json:"log"`
	CORS      CORSConfig      `json:"cors"`
	Email     EmailConfig     `json:"email"`
	Upload    UploadConfig    `json:"upload"`
	RateLimit RateLimitConfig `json:"rate_limit"`

	Environment string `json:"environment"`
	Debug       bool   `json:"debug"`
}
