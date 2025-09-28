package request

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// CreateUserRequest represents the expected payload for creating a new user
type CreateUserRequest struct {
	Email     string `json:"email" validate:"required,email"`
	Username  string `json:"username" validate:"required,alphanum,min=3,max=50"`
	Password  string `json:"password" validate:"required,min=6,max=100"`
	FirstName string `json:"first_name" validate:"omitempty,max=100"`
	LastName  string `json:"last_name" validate:"omitempty,max=100"`
}

// UpdateUserRequest represents the expected payload for updating user details
type UpdateUserRequest struct {
	Email       *string    `json:"email" validate:"omitempty,email"`
	Username    *string    `json:"username" validate:"omitempty,alphanum,min=3,max=50"`
	FirstName   *string    `json:"first_name" validate:"omitempty,max=100"`
	LastName    *string    `json:"last_name" validate:"omitempty,max=100"`
	Bio         *string    `json:"bio" validate:"omitempty,max=500"`
	Phone       *string    `json:"phone" validate:"omitempty,max=20"`
	Avatar      *string    `json:"avatar" validate:"omitempty,max=255"`
	DateOfBirth *time.Time `json:"date_of_birth,omitempty"`
	IsActive    *bool      `json:"is_active" validate:"omitempty"`
}

// UpdateUserProfileRequest represents the request to update user profile (self-service)
type UpdateUserProfileRequest struct {
	FirstName   *string    `json:"first_name,omitempty" validate:"omitempty,max=100"`
	LastName    *string    `json:"last_name,omitempty" validate:"omitempty,max=100"`
	Bio         *string    `json:"bio,omitempty" validate:"omitempty,max=1000"`
	Phone       *string    `json:"phone,omitempty" validate:"omitempty,max=20,phone"`
	Avatar      *string    `json:"avatar,omitempty" validate:"omitempty,url,max=500"`
	DateOfBirth *time.Time `json:"date_of_birth,omitempty"`
}

// ChangePasswordRequest represents the request to change user password
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=6,max=100"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=NewPassword"`
}

// BulkUserActionRequest represents bulk operations on users
type BulkUserActionRequest struct {
	UserIDs []string `json:"user_ids" validate:"required,min=1,max=100,dive,uuid4"`
	Action  string   `json:"action" validate:"required,oneof=activate deactivate delete"`
}

// UserListQuery represents query parameters for listing users
type UserListQuery struct {
	Page     int    `query:"page"`
	PageSize int    `query:"page_size"`
	Search   string `query:"search"`
	SortBy   string `query:"sort_by"`
	Order    string `query:"order"`
	Status   string `query:"status"` // active, inactive, all
	Role     string `query:"role"`   // admin, user, all
}

// UserExportQuery represents query parameters for exporting users
type UserExportQuery struct {
	Format   string `query:"format"` // csv, excel, json
	Search   string `query:"search"`
	Status   string `query:"status"`
	Role     string `query:"role"`
	FromDate string `query:"from_date"` // YYYY-MM-DD
	ToDate   string `query:"to_date"`   // YYYY-MM-DD
}

// UserImportOptions represents options for user import
type UserImportOptions struct {
	UpdateExisting      bool `json:"update_existing,omitempty"`      // Update if user exists
	SendWelcomeEmail    bool `json:"send_welcome_email,omitempty"`   // Send welcome email to new users
	RequireVerification bool `json:"require_verification,omitempty"` // Require email verification
}

// UserImportRequest represents the request to import users
type UserImportRequest struct {
	Format  string              `json:"format" validate:"required,oneof=csv json"`
	Data    []CreateUserRequest `json:"data,omitempty" validate:"required_if=Format json,dive"`
	Options UserImportOptions   `json:"options,omitempty"`
	DryRun  bool                `json:"dry_run,omitempty"` // Test import without saving
}

// Validation methods for each request struct

func (r *CreateUserRequest) Validate() error {
	if err := v.Struct(r); err != nil {
		return fmt.Errorf("validation error: %w", err)
	}

	r.Email = strings.TrimSpace(strings.ToLower(r.Email))
	r.Username = strings.TrimSpace(strings.ToLower(r.Username))
	r.FirstName = strings.TrimSpace(r.FirstName)
	r.LastName = strings.TrimSpace(r.LastName)

	// Additional business validations
	if r.Username != "" && !isValidUsername(r.Username) {
		return fmt.Errorf("username can only contain letters, numbers, and underscores")
	}

	return nil
}

func (r *UpdateUserRequest) Validate() error {
	if err := v.Struct(r); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Sanitize fields if they exist
	if r.Email != nil {
		email := strings.TrimSpace(strings.ToLower(*r.Email))
		r.Email = &email
	}
	if r.Username != nil {
		username := strings.TrimSpace(strings.ToLower(*r.Username))
		r.Username = &username

		// Validate username format
		if !isValidUsername(*r.Username) {
			return fmt.Errorf("username can only contain letters, numbers, and underscores")
		}
	}
	if r.FirstName != nil {
		firstName := strings.TrimSpace(*r.FirstName)
		r.FirstName = &firstName
	}
	if r.LastName != nil {
		lastName := strings.TrimSpace(*r.LastName)
		r.LastName = &lastName
	}
	if r.Bio != nil {
		bio := strings.TrimSpace(*r.Bio)
		r.Bio = &bio
	}
	if r.Phone != nil {
		phone := strings.TrimSpace(*r.Phone)
		r.Phone = &phone
	}

	// Validate date of birth
	if r.DateOfBirth != nil {
		if r.DateOfBirth.After(time.Now()) {
			return fmt.Errorf("date of birth cannot be in the future")
		}
		if r.DateOfBirth.Before(time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)) {
			return fmt.Errorf("date of birth is too far in the past")
		}
	}

	return nil
}

func (r *UpdateUserProfileRequest) Validate() error {
	if err := v.Struct(r); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Sanitize fields
	if r.FirstName != nil {
		firstName := strings.TrimSpace(*r.FirstName)
		r.FirstName = &firstName
	}
	if r.LastName != nil {
		lastName := strings.TrimSpace(*r.LastName)
		r.LastName = &lastName
	}
	if r.Bio != nil {
		bio := strings.TrimSpace(*r.Bio)
		r.Bio = &bio
	}
	if r.Phone != nil {
		phone := strings.TrimSpace(*r.Phone)
		r.Phone = &phone
	}

	// Validate date of birth
	if r.DateOfBirth != nil {
		if r.DateOfBirth.After(time.Now()) {
			return fmt.Errorf("date of birth cannot be in the future")
		}
		if r.DateOfBirth.Before(time.Date(1900, 1, 1, 0, 0, 0, 0, time.UTC)) {
			return fmt.Errorf("date of birth is too far in the past")
		}
	}

	return nil
}

// Validate ensures the ChangePasswordRequest fields meet the required criteria
func (r *ChangePasswordRequest) Validate() error {
	if err := v.Struct(r); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Additional password strength validation
	if !isStrongPassword(r.NewPassword) {
		return fmt.Errorf("password must contain at least one uppercase letter, one lowercase letter, one number, and one special character")
	}

	return nil
}

func (r *BulkUserActionRequest) Validate() error {
	if err := v.Struct(r); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Remove duplicates from user IDs
	userIDMap := make(map[string]bool)
	uniqueUserIDs := make([]string, 0, len(r.UserIDs))

	for _, userID := range r.UserIDs {
		if !userIDMap[userID] {
			userIDMap[userID] = true
			uniqueUserIDs = append(uniqueUserIDs, userID)
		}
	}

	r.UserIDs = uniqueUserIDs
	return nil
}

func (r *UserImportRequest) Validate() error {
	return v.Struct(r)
}

// Conversion methods
func (r *UpdateUserRequest) ToMap() map[string]interface{} {
	updates := make(map[string]interface{})

	if r.Email != nil {
		updates["email"] = *r.Email
	}
	if r.Username != nil {
		updates["username"] = *r.Username
	}
	if r.FirstName != nil {
		updates["first_name"] = *r.FirstName
	}
	if r.LastName != nil {
		updates["last_name"] = *r.LastName
	}
	if r.Bio != nil {
		updates["bio"] = *r.Bio
	}
	if r.Phone != nil {
		updates["phone"] = *r.Phone
	}
	if r.Avatar != nil {
		updates["avatar"] = *r.Avatar
	}
	if r.DateOfBirth != nil {
		updates["date_of_birth"] = *r.DateOfBirth
	}
	if r.IsActive != nil {
		updates["is_active"] = *r.IsActive
	}

	return updates
}

func (r *UpdateUserProfileRequest) ToMap() map[string]interface{} {
	updates := make(map[string]interface{})

	if r.FirstName != nil {
		updates["first_name"] = *r.FirstName
	}
	if r.LastName != nil {
		updates["last_name"] = *r.LastName
	}
	if r.Bio != nil {
		updates["bio"] = *r.Bio
	}
	if r.Phone != nil {
		updates["phone"] = *r.Phone
	}
	if r.Avatar != nil {
		updates["avatar"] = *r.Avatar
	}
	if r.DateOfBirth != nil {
		updates["date_of_birth"] = *r.DateOfBirth
	}

	return updates
}

// Query parsing methods
func ParseUserListQuery(r *http.Request) *UserListQuery {
	query := &UserListQuery{
		Page:     1,
		PageSize: 10,
		SortBy:   "created_at",
		Order:    "desc",
		Status:   "all",
		Role:     "all",
	}

	if pageStr := r.URL.Query().Get("page"); pageStr != "" {
		if page, err := strconv.Atoi(pageStr); err == nil && page > 0 {
			query.Page = page
		}
	}

	if pageSizeStr := r.URL.Query().Get("page_size"); pageSizeStr != "" {
		if pageSize, err := strconv.Atoi(pageSizeStr); err == nil && pageSize > 0 && pageSize <= 100 {
			query.PageSize = pageSize
		}
	}

	if search := r.URL.Query().Get("search"); search != "" {
		query.Search = strings.TrimSpace(search)
	}

	if sortBy := r.URL.Query().Get("sort_by"); sortBy != "" {
		allowedSortFields := []string{"email", "username", "first_name", "last_name", "created_at", "updated_at", "last_login_at"}
		for _, field := range allowedSortFields {
			if sortBy == field {
				query.SortBy = sortBy
				break
			}
		}
	}

	if order := r.URL.Query().Get("order"); order != "" {
		if order == "asc" || order == "desc" {
			query.Order = order
		}
	}

	if status := r.URL.Query().Get("status"); status != "" {
		if status == "active" || status == "inactive" || status == "all" {
			query.Status = status
		}
	}

	if role := r.URL.Query().Get("role"); role != "" {
		if role == "admin" || role == "user" || role == "all" {
			query.Role = role
		}
	}

	return query
}

func ParseUserExportQuery(r *http.Request) *UserExportQuery {
	query := &UserExportQuery{
		Format: "csv",
		Status: "all",
		Role:   "all",
	}

	if format := r.URL.Query().Get("format"); format != "" {
		if format == "csv" || format == "excel" || format == "json" {
			query.Format = format
		}
	}

	if search := r.URL.Query().Get("search"); search != "" {
		query.Search = strings.TrimSpace(search)
	}

	if status := r.URL.Query().Get("status"); status != "" {
		if status == "active" || status == "inactive" || status == "all" {
			query.Status = status
		}
	}

	if role := r.URL.Query().Get("role"); role != "" {
		if role == "admin" || role == "user" || role == "all" {
			query.Role = role
		}
	}

	if fromDate := r.URL.Query().Get("from_date"); fromDate != "" {
		query.FromDate = fromDate
	}

	if toDate := r.URL.Query().Get("to_date"); toDate != "" {
		query.ToDate = toDate
	}

	return query
}