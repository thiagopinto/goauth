package response

import (
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/thiagopinto/goauth/internal/entity"
)

// UserResponse represents a user in API responses
type UserResponse struct {
	ID              uuid.UUID  `json:"id"`
	Email           string     `json:"email"`
	Username        string     `json:"username"`
	FirstName       string     `json:"first_name"`
	LastName        string     `json:"last_name"`
	FullName        string     `json:"full_name"`
	IsActive        bool       `json:"is_active"`
	IsAdmin         bool       `json:"is_admin"`
	Avatar          *string    `json:"avatar,omitempty"`
	Bio             *string    `json:"bio,omitempty"`
	Phone           *string    `json:"phone,omitempty"`
	DateOfBirth     *time.Time `json:"date_of_birth,omitempty"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	LastLoginAt     *time.Time `json:"last_login_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// UserListResponse represents paginated list of users
type UserListResponse struct {
	Users      []*UserResponse `json:"users"`
	Pagination *Pagination     `json:"pagination"`
	Summary    *UserSummary    `json:"summary,omitempty"`
}

// UserProfileResponse represents user profile information (self-service)
type UserProfileResponse struct {
	ID          uuid.UUID  `json:"id"`
	Email       string     `json:"email"`
	Username    string     `json:"username"`
	FirstName   string     `json:"first_name"`
	LastName    string     `json:"last_name"`
	FullName    string     `json:"full_name"`
	Avatar      *string    `json:"avatar,omitempty"`
	Bio         *string    `json:"bio,omitempty"`
	Phone       *string    `json:"phone,omitempty"`
	DateOfBirth *time.Time `json:"date_of_birth,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	// Exclude sensitive admin fields
}

// UserSummaryResponse represents aggregated user statistics
type UserSummaryResponse struct {
	TotalUsers    int64 `json:"total_users"`
	ActiveUsers   int64 `json:"active_users"`
	InactiveUsers int64 `json:"inactive_users"`
	AdminUsers    int64 `json:"admin_users"`
	NewUsersToday int64 `json:"new_users_today"`
	NewUsersWeek  int64 `json:"new_users_week"`
	NewUsersMonth int64 `json:"new_users_month"`
}

// BulkUserActionResponse represents bulk operation results
type BulkUserActionResponse struct {
	Action         string          `json:"action"`
	TotalRequested int             `json:"total_requested"`
	Successful     int             `json:"successful"`
	Failed         int             `json:"failed"`
	Results        []*ActionResult `json:"results,omitempty"`
	Errors         []*ActionError  `json:"errors,omitempty"`
}

// ActionResult represents individual action result
type ActionResult struct {
	UserID  uuid.UUID `json:"user_id"`
	Success bool      `json:"success"`
	Message string    `json:"message,omitempty"`
}

// ActionError represents individual action error
type ActionError struct {
	UserID uuid.UUID `json:"user_id"`
	Error  string    `json:"error"`
}

// UserImportResponse represents user import results
type UserImportResponse struct {
	TotalProcessed int             `json:"total_processed"`
	Created        int             `json:"created"`
	Updated        int             `json:"updated"`
	Failed         int             `json:"failed"`
	DryRun         bool            `json:"dry_run"`
	Results        []*ImportResult `json:"results,omitempty"`
	Errors         []*ImportError  `json:"errors,omitempty"`
	Summary        *ImportSummary  `json:"summary,omitempty"`
}

// ImportResult represents individual import result
type ImportResult struct {
	Email   string    `json:"email"`
	Action  string    `json:"action"` // created, updated, skipped
	UserID  uuid.UUID `json:"user_id,omitempty"`
	Message string    `json:"message,omitempty"`
}

// ImportError represents individual import error
type ImportError struct {
	Row     int    `json:"row,omitempty"`
	Email   string `json:"email,omitempty"`
	Field   string `json:"field,omitempty"`
	Error   string `json:"error"`
	Message string `json:"message"`
}

// ImportSummary represents import operation summary
type ImportSummary struct {
	StartTime      time.Time `json:"start_time"`
	EndTime        time.Time `json:"end_time"`
	DurationMs     int64     `json:"duration_ms"`
	ProcessingRate float64   `json:"processing_rate"` // users per second
}

// UserExportResponse represents user export metadata
type UserExportResponse struct {
	Format      string    `json:"format"`
	TotalUsers  int       `json:"total_users"`
	Filename    string    `json:"filename"`
	Size        int64     `json:"size"`
	ExportedAt  time.Time `json:"exported_at"`
	DownloadURL string    `json:"download_url,omitempty"`
}

// Pagination represents pagination metadata
type Pagination struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	HasNext    bool  `json:"has_next"`
	HasPrev    bool  `json:"has_prev"`
}

// UserSummary represents summary statistics for user list
type UserSummary struct {
	ActiveCount   int64 `json:"active_count"`
	InactiveCount int64 `json:"inactive_count"`
	AdminCount    int64 `json:"admin_count"`
	VerifiedCount int64 `json:"verified_count"`
}

// Factory functions for UserResponse
func NewUserResponse(user *entity.User) *UserResponse {
	return &UserResponse{
		ID:              user.ID,
		Email:           user.Email,
		Username:        user.Username,
		FirstName:       user.FirstName,
		LastName:        user.LastName,
		FullName:        user.GetFullName(),
		IsActive:        user.IsActive,
		IsAdmin:         user.IsAdmin,
		Avatar:          user.Avatar,
		Bio:             user.Bio,
		Phone:           user.Phone,
		DateOfBirth:     user.DateOfBirth,
		EmailVerifiedAt: user.EmailVerifiedAt,
		LastLoginAt:     user.LastLoginAt,
		CreatedAt:       user.CreatedAt,
		UpdatedAt:       user.UpdatedAt,
	}
}

func NewUserProfileResponse(user *entity.User) *UserProfileResponse {
	return &UserProfileResponse{
		ID:          user.ID,
		Email:       user.Email,
		Username:    user.Username,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		FullName:    user.GetFullName(),
		Avatar:      user.Avatar,
		Bio:         user.Bio,
		Phone:       user.Phone,
		DateOfBirth: user.DateOfBirth,
		CreatedAt:   user.CreatedAt,
		UpdatedAt:   user.UpdatedAt,
	}
}

func NewUserListResponse(users []*entity.User, page, pageSize int, total int64) *UserListResponse {
	userResponses := make([]*UserResponse, len(users))
	for i, user := range users {
		userResponses[i] = NewUserResponse(user)
	}

	totalPages := int(total / int64(pageSize))
	if total%int64(pageSize) != 0 {
		totalPages++
	}

	pagination := &Pagination{
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}

	// Calculate summary statistics
	summary := calculateUserSummary(users)

	return &UserListResponse{
		Users:      userResponses,
		Pagination: pagination,
		Summary:    summary,
	}
}

func NewBulkUserActionResponse(action string, totalRequested int) *BulkUserActionResponse {
	return &BulkUserActionResponse{
		Action:         action,
		TotalRequested: totalRequested,
		Successful:     0,
		Failed:         0,
		Results:        make([]*ActionResult, 0),
		Errors:         make([]*ActionError, 0),
	}
}

func NewUserImportResponse(dryRun bool) *UserImportResponse {
	return &UserImportResponse{
		TotalProcessed: 0,
		Created:        0,
		Updated:        0,
		Failed:         0,
		DryRun:         dryRun,
		Results:        make([]*ImportResult, 0),
		Errors:         make([]*ImportError, 0),
		Summary: &ImportSummary{
			StartTime: time.Now(),
		},
	}
}

// Helper methods for bulk response
func (r *BulkUserActionResponse) AddSuccess(userID uuid.UUID, message string) {
	r.Successful++
	r.Results = append(r.Results, &ActionResult{
		UserID:  userID,
		Success: true,
		Message: message,
	})
}

func (r *BulkUserActionResponse) AddError(userID uuid.UUID, err string) {
	r.Failed++
	r.Errors = append(r.Errors, &ActionError{
		UserID: userID,
		Error:  err,
	})
}

// Helper methods for import response
func (r *UserImportResponse) AddCreated(email string, userID uuid.UUID) {
	r.TotalProcessed++
	r.Created++
	r.Results = append(r.Results, &ImportResult{
		Email:  email,
		Action: "created",
		UserID: userID,
	})
}

func (r *UserImportResponse) AddUpdated(email string, userID uuid.UUID) {
	r.TotalProcessed++
	r.Updated++
	r.Results = append(r.Results, &ImportResult{
		Email:  email,
		Action: "updated",
		UserID: userID,
	})
}

func (r *UserImportResponse) AddError(row int, email, field, message string) {
	r.TotalProcessed++
	r.Failed++
	r.Errors = append(r.Errors, &ImportError{
		Row:     row,
		Email:   email,
		Field:   field,
		Error:   message,
		Message: message,
	})
}

func (r *UserImportResponse) Finalize() {
	if r.Summary != nil {
		r.Summary.EndTime = time.Now()
		duration := r.Summary.EndTime.Sub(r.Summary.StartTime)
		r.Summary.DurationMs = duration.Milliseconds() // Calculate in milliseconds
		if duration.Seconds() > 0 {
			r.Summary.ProcessingRate = float64(r.TotalProcessed) / duration.Seconds()
		}
	}
}

// Utility functions
func calculateUserSummary(users []*entity.User) *UserSummary {
	summary := &UserSummary{}

	for _, user := range users {
		if user.IsActive {
			summary.ActiveCount++
		} else {
			summary.InactiveCount++
		}

		if user.IsAdmin {
			summary.AdminCount++
		}

		if user.IsEmailVerified() {
			summary.VerifiedCount++
		}
	}

	return summary
}

// Specialized response helpers for user operations
func UserCreated(w http.ResponseWriter, user *entity.User) {
	userResponse := NewUserResponse(user)
	Created(w, "User created successfully", userResponse)
}

func UserUpdated(w http.ResponseWriter, user *entity.User) {
	userResponse := NewUserResponse(user)
	Success(w, "User updated successfully", userResponse)
}

func UserDeleted(w http.ResponseWriter) {
	Success(w, "User deleted successfully", nil)
}

func UserList(w http.ResponseWriter, users []*entity.User, page, pageSize int, total int64) {
	userListResponse := NewUserListResponse(users, page, pageSize, total)
	Success(w, "Users retrieved successfully", userListResponse)
}

func UserProfile(w http.ResponseWriter, user *entity.User) {
	userProfileResponse := NewUserProfileResponse(user)
	Success(w, "Profile retrieved successfully", userProfileResponse)
}

func BulkActionCompleted(w http.ResponseWriter, response *BulkUserActionResponse) {
	message := fmt.Sprintf("Bulk %s completed: %d successful, %d failed",
		response.Action, response.Successful, response.Failed)
	Success(w, message, response)
}

func ImportCompleted(w http.ResponseWriter, response *UserImportResponse) {
	var message string
	if response.DryRun {
		message = fmt.Sprintf("Import validation completed: %d would be created, %d would be updated, %d failed",
			response.Created, response.Updated, response.Failed)
	} else {
		message = fmt.Sprintf("Import completed: %d created, %d updated, %d failed",
			response.Created, response.Updated, response.Failed)
	}
	Success(w, message, response)
}

func ExportCompleted(w http.ResponseWriter, response *UserExportResponse) {
	Success(w, "Export completed successfully", response)
}
