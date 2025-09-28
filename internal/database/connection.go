package database

import (
	"fmt"
	"log"
	"time"

	"github.com/thiagopinto/goauth/internal/config"
	"github.com/thiagopinto/goauth/internal/entity"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// Connect stablishes the database connection PostgreSQL using GORM
func Connect() (*gorm.DB, error) {
	cfg := config.GetDatabaseConfig()

	// Configurar logger do GORM baseado no ambiente
	var logLevel logger.LogLevel

	if config.IsDevelopment() {
		logLevel = logger.Info
	} else {
		logLevel = logger.Error
	}

	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	}

	db, err := gorm.Open(postgres.Open(cfg.DSN()), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get generic database object: %w", err)
	}

	// Configurar pool de conexões
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	// Testar conexão
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	DB = db
	return DB, nil
}

// AutoMigrate executa as migrações automaticamente usando GORM AutoMigrate
func AutoMigrate() error {
	if DB == nil {
		return fmt.Errorf("database connection not initialized")
	}

	log.Println("Running database migrations...")

	// Custom migration for 'roles' column from text[] to jsonb
	if err := migrateRolesColumn(DB); err != nil {
		return fmt.Errorf("failed to migrate roles column: %w", err)
	}

	// Execute AutoMigrate para todos os models
	err := DB.AutoMigrate(
		&entity.User{},
		// Adicionar outros models aqui conforme necessário
		// &entity.Product{},
		// &entity.Order{},
	)

	if err != nil {
		return fmt.Errorf("failed to run auto migration: %w", err)
	}

	log.Println("Database migrations completed successfully")
	return nil
}

// GetDB retorna a instância do banco de dados
func GetDB() *gorm.DB {
	if DB == nil {
		log.Fatal("Database connection not initialized. Call database.Connect() first.")
	}
	return DB
}

// Close fecha a conexão com o banco de dados
func Close() error {
	if DB == nil {
		return nil
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	return sqlDB.Close()
}

// HealthCheck verifica se o banco está respondendo
func HealthCheck() error {
	if DB == nil {
		return fmt.Errorf("database connection not initialized")
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return err
	}

	return sqlDB.Ping()
}

// migrateRolesColumn handles the migration of the 'roles' column from text[] to jsonb
func migrateRolesColumn(db *gorm.DB) error {
	var count int64
	// Check if the 'users' table exists
	if err := db.Raw("SELECT count(*) FROM information_schema.tables WHERE table_schema = CURRENT_SCHEMA() AND table_name = ?", "users").Scan(&count).Error; err != nil {
		return fmt.Errorf("failed to check for users table existence: %w", err)
	}

	if count == 0 {
		// Table does not exist, no need to migrate column yet
		return nil
	}

	var columnType string
	// Check the current type of the 'roles' column
	if err := db.Raw("SELECT data_type FROM information_schema.columns WHERE table_schema = CURRENT_SCHEMA() AND table_name = ? AND column_name = ?", "users", "roles").Scan(&columnType).Error; err != nil {
		// If column does not exist, GORM AutoMigrate will create it correctly
		return nil
	}

	if columnType == "ARRAY" {
		log.Println("Migrating 'roles' column from text[] to jsonb...")
		// Perform the migration
		if err := db.Exec("ALTER TABLE users ALTER COLUMN roles TYPE jsonb USING to_jsonb(roles)").Error; err != nil {
			return fmt.Errorf("failed to alter roles column type: %w", err)
		}
		log.Println("'roles' column migrated successfully to jsonb.")
	}

	return nil
}

// GetStats retorna estatísticas da conexão
func GetStats() map[string]interface{} {
	if DB == nil {
		return map[string]interface{}{"status": "not_connected"}
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return map[string]interface{}{"status": "error", "error": err.Error()}
	}

	stats := sqlDB.Stats()
	return map[string]interface{}{
		"status":           "connected",
		"open_connections": stats.OpenConnections,
		"in_use":           stats.InUse,
		"idle":             stats.Idle,
		"max_open_conns":   stats.MaxOpenConnections,
		"max_lifetime":     stats.MaxLifetimeClosed,
		"max_idle_time":    stats.MaxIdleTimeClosed,
	}
}
