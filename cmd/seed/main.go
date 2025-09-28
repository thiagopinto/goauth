package main

import (
	"flag"
	"log"

	"github.com/thiagopinto/goauth/internal/config"
	"github.com/thiagopinto/goauth/internal/database"
	"github.com/thiagopinto/goauth/internal/repository"
	"github.com/thiagopinto/goauth/internal/seeder"
	"github.com/thiagopinto/goauth/internal/service"
)

func main() {
	// Define a flag for the number of users to seed
	numUsers := flag.Int("num-users", 10, "Number of users to seed")
	flag.Parse()

	// Load configuration
	_, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Connect to database
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer func() {
		if err := database.Close(); err != nil {
			log.Printf("Error closing database: %v", err)
		}
	}()

	// Run auto migrations
	if err := database.AutoMigrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize dependencies
	userRepository := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepository, nil) // Email service is not needed for seeding

	// Run seeders
	log.Println("Running database seeders...")

	userSeeder := seeder.NewUserSeeder(userService)
	if err := userSeeder.Seed(*numUsers); err != nil { // Seed specified number of users
		log.Fatalf("Failed to seed users: %v", err)
	}

	log.Println("Database seeding completed successfully")
}
