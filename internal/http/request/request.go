package request

import (
	"encoding/json"
	"fmt"
	"io"
	"log" // Added this line
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Global validator instance
var v = validator.New()

// DecodeJSON decodes a JSON request body into a struct.
func DecodeJSON(r *http.Request, v interface{}) error {
	defer func() {
		if err := r.Body.Close(); err != nil {
			log.Printf("Error closing request body: %v", err)
		}
	}()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return fmt.Errorf("failed to read request body: %w", err)
	}

	if len(body) == 0 {
		return fmt.Errorf("request body is empty")
	}

	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("failed to decode JSON: %w", err)
	}

	return nil
}

// RegisterCustomValidations registers custom validation rules.
func RegisterCustomValidations() {
	if err := v.RegisterValidation("phone", validatePhone); err != nil {
		log.Fatalf("Failed to register phone validation: %v", err)
	}
	if err := v.RegisterValidation("username_format", validateUsernameFormat); err != nil {
		log.Fatalf("Failed to register username format validation: %v", err)
	}
}

func validatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	if phone == "" {
		return true // Optional field
	}

	// Basic phone validation - customize based on your needs
	// This is a simple validation, you might want to use a more sophisticated library
	phone = strings.ReplaceAll(phone, " ", "")
	phone = strings.ReplaceAll(phone, "-", "")
	phone = strings.ReplaceAll(phone, "(", "")
	phone = strings.ReplaceAll(phone, ")", "")

	if len(phone) < 10 || len(phone) > 15 {
		return false
	}

	for _, char := range phone {
		if char < '0' || char > '9' {
			if char != '+' {
				return false
			}
		}
	}

	return true
}

func validateUsernameFormat(fl validator.FieldLevel) bool {
	username := fl.Field().String()
	return isValidUsername(username)
}

func isValidUsername(username string) bool {
	// Username can only contain letters, numbers, and underscores
	for _, char := range username {
		if (char < 'a' || char > 'z') && // Applied De Morgan's law
			(char < 'A' || char > 'Z') &&
			(char < '0' || char > '9') {
			return false
		}
	}
	return true
}

// isStrongPassword checks if the password meets strength requirements
func isStrongPassword(password string) bool {
	var (
		hasUpper   = false
		hasLower   = false
		hasNumber  = false
		hasSpecial = false
	)

	for _, char := range password {
		switch {
		case char >= 'A' && char <= 'Z':
			hasUpper = true
		case char >= 'a' && char <= 'z':
			hasLower = true
		case char >= '0' && char <= '9':
			hasNumber = true
		case strings.ContainsRune("!@#$%^&*()_+-=[]{}|;:,.<>?`", char): // Added ` to special chars
			hasSpecial = true
		}
	}

	return hasUpper && hasLower && hasNumber && hasSpecial
}