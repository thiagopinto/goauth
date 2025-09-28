package service

import (
	"log" // Added this line
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"github.com/thiagopinto/goauth/internal/apperror"
	"github.com/thiagopinto/goauth/internal/entity"
)

type userService struct {
	userRepo     entity.UserRepository
	emailService EmailService
	validator    *validator.Validate
}

// NewUserService creates a new user service
func NewUserService(userRepo entity.UserRepository, emailService EmailService) entity.UserService {
	return &userService{
		userRepo:     userRepo,
		emailService: emailService,
		validator:    validator.New(),
	}
}

// CreateUser creates a new user with validation
func (s *userService) CreateUser(email, username, password, firstName, lastName string) (*entity.User, error) {
	// Sanitize input
	email = strings.TrimSpace(strings.ToLower(email))
	username = strings.TrimSpace(strings.ToLower(username))

	// Create user entity
	user := &entity.User{
		Email:    email,
		Username: username,
		Password: password, // Will be hashed in BeforeCreate hook
		FirstName: firstName,
		LastName:  lastName,
		IsActive: false, // User will be activated after email verification
		IsAdmin:  false,
	}

	// Generate verification token
	if err := user.GenerateVerificationToken(); err != nil {
		return nil, apperror.NewInternalServer("failed to generate verification token", err)
	}

	// Validate user
	if err := s.validator.Struct(user); err != nil {
		return nil, apperror.NewValidation("validation failed", nil, err)
	}

	// Additional business validations
	if len(password) < 6 {
		return nil, apperror.NewBadRequest("password must be at least 6 characters long", nil)
	}

	// Check if email already exists
	if existingUser, _ := s.userRepo.GetByEmail(email); existingUser != nil {
		return nil, apperror.NewConflict("email already registered", nil)
	}

	// Check if username already exists
	if existingUser, _ := s.userRepo.GetByUsername(username); existingUser != nil {
		return nil, apperror.NewConflict("username already taken", nil)
	}

	// Create user
	if err := s.userRepo.Create(user); err != nil {
		return nil, apperror.NewInternalServer("failed to create user", err)
	}

	// Send verification email
	if s.emailService != nil {
		if err := s.emailService.SendVerificationEmail(user, *user.VerificationToken); err != nil {
			// In a real application, you might want to handle this error more gracefully
			// For example, you could queue the email to be sent later.
			return nil, apperror.NewInternalServer("failed to send verification email", err)
		}
	}

	return user, nil
}

// VerifyEmail verifies a user's email address.
func (s *userService) VerifyEmail(token string) (*entity.User, error) {
	user, err := s.userRepo.GetByVerificationToken(token)
	if err != nil {
		return nil, apperror.NewBadRequest("invalid verification token", err)
	}

	if user.VerificationTokenExpiresAt.Before(time.Now()) {
		return nil, apperror.NewBadRequest("verification token has expired", nil)
	}

	user.MarkEmailAsVerified()
	user.IsActive = true

	if err := s.userRepo.Update(user); err != nil {
		return nil, apperror.NewInternalServer("failed to update user", err)
	}

	return user, nil
}

// GetUserByID retrieves a user by ID
func (s *userService) GetUserByID(id uuid.UUID) (*entity.User, error) {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, apperror.NewNotFound("user not found", err)
	}
	return user, nil
}

// GetUserByEmail retrieves a user by email
func (s *userService) GetUserByEmail(email string) (*entity.User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, apperror.NewNotFound("user not found", err)
	}
	return user, nil
}

// GetUserByUsername retrieves a user by username
func (s *userService) GetUserByUsername(username string) (*entity.User, error) {
	username = strings.TrimSpace(strings.ToLower(username))
	user, err := s.userRepo.GetByUsername(username)
	if err != nil {
		return nil, apperror.NewNotFound("user not found", err)
	}
	return user, nil
}

// UpdateUser updates user fields
func (s *userService) UpdateUser(id uuid.UUID, updates map[string]interface{}) (*entity.User, error) {
	// Get existing user
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return nil, apperror.NewNotFound("user not found", err)
	}

	// Update fields
	for field, value := range updates {
		switch field {
		case "email":
			if email, ok := value.(string); ok {
				user.Email = strings.TrimSpace(strings.ToLower(email))
			}
		case "username":
			if username, ok := value.(string); ok {
				user.Username = strings.TrimSpace(strings.ToLower(username))
			}
		case "first_name":
			if firstName, ok := value.(string); ok {
				user.FirstName = strings.TrimSpace(firstName)
			}
		case "last_name":
			if lastName, ok := value.(string); ok {
				user.LastName = strings.TrimSpace(lastName)
			}
		case "bio":
			if bio, ok := value.(string); ok {
				user.Bio = &bio
			}
		case "phone":
			if phone, ok := value.(string); ok {
				user.Phone = &phone
			}
		case "is_active":
			if isActive, ok := value.(bool); ok {
				user.IsActive = isActive
			}
		case "avatar":
			if avatar, ok := value.(string); ok {
				user.Avatar = &avatar
			}
		}
	}

	// Validate updated user
	if err := s.validator.Struct(user); err != nil {
		return nil, apperror.NewValidation("validation failed", nil, err)
	}

	// Update user
	if err := s.userRepo.Update(user); err != nil {
		return nil, apperror.NewInternalServer("failed to update user", err)
	}

	return user, nil
}

// ChangePassword changes user password
func (s *userService) ChangePassword(id uuid.UUID, oldPassword, newPassword string) error {
	// Get user
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return apperror.NewNotFound("user not found", err)
	}

	// Verify old password
	if !user.CheckPassword(oldPassword) {
		return apperror.NewBadRequest("invalid current password", nil)
	}

	// Validate new password
	if len(newPassword) < 6 {
		return apperror.NewBadRequest("new password must be at least 6 characters long", nil)
	}

	// Set new password (will be hashed in BeforeUpdate hook)
	user.Password = newPassword

	// Update user
	if err := s.userRepo.Update(user); err != nil {
		return apperror.NewInternalServer("failed to update password", err)
	}

	return nil
}

// DeleteUser soft deletes a user
func (s *userService) DeleteUser(id uuid.UUID) error {
	// Check if user exists
	if _, err := s.userRepo.GetByID(id); err != nil {
		return apperror.NewNotFound("user not found", err)
	}

	// Delete user
	if err := s.userRepo.Delete(id); err != nil {
		return apperror.NewInternalServer("failed to delete user", err)
	}

	return nil
}

// ListUsers retrieves paginated list of users
func (s *userService) ListUsers(page, pageSize int) ([]*entity.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	users, err := s.userRepo.List(offset, pageSize)
	if err != nil {
		return nil, 0, apperror.NewInternalServer("failed to list users", err)
	}

	total, err := s.userRepo.Count()
	if err != nil {
		return nil, 0, apperror.NewInternalServer("failed to count users", err)
	}

	return users, total, nil
}

// SearchUsers searches users by query
func (s *userService) SearchUsers(query string, page, pageSize int) ([]*entity.User, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	query = strings.TrimSpace(query)

	if query == "" {
		return s.ListUsers(page, pageSize)
	}

	users, err := s.userRepo.SearchByEmailOrUsername(query, offset, pageSize)
	if err != nil {
		return nil, 0, apperror.NewInternalServer("failed to search users", err)
	}

	// For search, we don't return total count as it's expensive to calculate
	// In a real scenario, you might want to implement a separate count method for search
	return users, int64(len(users)), nil
}

// AuthenticateUser authenticates user with email/username and password
func (s *userService) AuthenticateUser(emailOrUsername, password string) (*entity.User, error) {
	emailOrUsername = strings.TrimSpace(strings.ToLower(emailOrUsername))

	var user *entity.User
	var err error

	// Try to find by email first
	if strings.Contains(emailOrUsername, "@") {
		user, err = s.userRepo.GetByEmail(emailOrUsername)
	} else {
		user, err = s.userRepo.GetByUsername(emailOrUsername)
	}

	if err != nil {
		return nil, apperror.NewUnauthorized("invalid credentials", err)
	}

	// Check if user is active
	if !user.IsActive {
		return nil, apperror.NewUnauthorized("account is disabled", nil)
	}

	// Verify password
	if !user.CheckPassword(password) {
		return nil, apperror.NewUnauthorized("invalid credentials", nil)
	}

	// Update last login
	user.UpdateLastLogin()
	if err := s.userRepo.Update(user); err != nil {
		log.Printf("Error updating user for last login: %v", err)
	}

	return user, nil
}

// RequestPasswordReset generates a password reset token and sends it to the user's email.
func (s *userService) RequestPasswordReset(email string) error {
	email = strings.TrimSpace(strings.ToLower(email))
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		// For security reasons, don't reveal if the email exists or not.
		return nil // Just return nil to avoid leaking user information
	}

	if err := user.GeneratePasswordResetToken(); err != nil {
		return apperror.NewInternalServer("failed to generate password reset token", err)
	}

	if err := s.userRepo.Update(user); err != nil {
		return apperror.NewInternalServer("failed to save password reset token", err)
	}

	if err := s.emailService.SendPasswordResetEmail(user, *user.PasswordResetToken); err != nil {
		return apperror.NewInternalServer("failed to send password reset email", err)
	}

	return nil
}

// ResetPassword validates the token and updates the user's password.
func (s *userService) ResetPassword(token, newPassword string) error {
	user, err := s.userRepo.GetByPasswordResetToken(token)
	if err != nil {
		return apperror.NewBadRequest("invalid or expired password reset token", err)
	}

	if user.PasswordResetTokenExpiresAt == nil || user.PasswordResetTokenExpiresAt.Before(time.Now()) {
		return apperror.NewBadRequest("invalid or expired password reset token", nil)
	}

	// Validate new password strength
	// Assuming a validator is available or adding a simple check here
	if len(newPassword) < 6 {
		return apperror.NewBadRequest("new password must be at least 6 characters long", nil)
	}

	// Set new password (will be hashed in BeforeUpdate hook)
	if err := user.SetPassword(newPassword); err != nil {
		return apperror.NewInternalServer("failed to set new password", err)
	}

	// Clear reset token fields
	user.PasswordResetToken = nil
	user.PasswordResetTokenExpiresAt = nil

	if err := s.userRepo.Update(user); err != nil {
		return apperror.NewInternalServer("failed to update user password", err)
	}

	return nil
}