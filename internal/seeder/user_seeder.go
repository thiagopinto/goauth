package seeder

import (
	"fmt"
	"log"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/thiagopinto/goauth/internal/entity"
)

// UserSeeder seeds fake user data.
type UserSeeder struct {
	userService entity.UserService
}

// NewUserSeeder creates a new UserSeeder.
func NewUserSeeder(userService entity.UserService) *UserSeeder {
	return &UserSeeder{userService: userService}
}

// Seed creates a specified number of fake users.
func (s *UserSeeder) Seed(count int) error {
	for i := 0; i < count; i++ {
		email := gofakeit.Email()
		username := gofakeit.Username()
		password := "Password123!" // Default password for seeded users
		firstName := gofakeit.FirstName()
		lastName := gofakeit.LastName()

		_, err := s.userService.CreateUser(email, username, password, firstName, lastName)
		if err != nil {
			// Log the error but continue seeding other users
			log.Printf("Failed to seed user %s: %v", email, err)
			continue
		}
		log.Printf("Seeded user: %s (%s)", username, email)
	}
	fmt.Printf("Successfully seeded %d users.\n", count)
	return nil
}
