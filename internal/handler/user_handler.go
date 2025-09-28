package handler

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/thiagopinto/goauth/internal/apperror"
	"github.com/thiagopinto/goauth/internal/entity"
	"github.com/thiagopinto/goauth/internal/http/request"
	"github.com/thiagopinto/goauth/internal/http/response"
	"github.com/thiagopinto/goauth/internal/middleware"
)

type UserHandler struct {
	userService entity.UserService
}

func NewUserHandler(userService entity.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// CreateUser handles POST /users
// @Summary Create a new user
// @Description Create a new user with the provided details.
// @Tags users
// @Accept json
// @Produce json
// @Param user body request.CreateUserRequest true "User creation request"
// @Success 201 {object} response.UserResponse "User created successfully"
// @Failure 400 {object} apperror.ErrorResponse "Bad request"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) error {
	var req request.CreateUserRequest

	if err := request.DecodeJSON(r, &req); err != nil {
		return apperror.NewBadRequest("Invalid JSON format", err)
	}

	if err := req.Validate(); err != nil {
		return apperror.NewValidation("Validation failed", nil, err)
	}

	user, err := h.userService.CreateUser(req.Email, req.Username, req.Password, req.FirstName, req.LastName)
	if err != nil {
		return err // Service layer already returns AppError
	}

	// Update additional fields if provided
	if req.FirstName != "" || req.LastName != "" {
		updates := make(map[string]interface{})
		if req.FirstName != "" {
			updates["first_name"] = req.FirstName
		}
		if req.LastName != "" {
			updates["last_name"] = req.LastName
		}

		if updatedUser, err := h.userService.UpdateUser(user.ID, updates); err == nil {
			user = updatedUser
		}
		// If update fails, still return the created user
	}

	response.UserCreated(w, user)
	return nil
}

// GetUser handles GET /users/{id}
// @Summary Get a user by ID
// @Description Get user details by their unique ID.
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} response.UserResponse "User retrieved successfully"
// @Failure 400 {object} apperror.ErrorResponse "Invalid user ID format"
// @Failure 404 {object} apperror.ErrorResponse "User not found"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /users/{id} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) error {
	userID, err := h.extractUserIDFromPath(r.URL.Path, "/users/")
	if err != nil {
		return apperror.NewBadRequest("Invalid user ID format", err)
	}

	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		return err // Service layer already returns AppError
	}

	userResponse := response.NewUserResponse(user)
	response.Success(w, "User retrieved successfully", userResponse)
	return nil
}

// GetUserProfile handles GET /users/{id}/profile (self-service)
// @Summary Get user profile by ID
// @Description Get details of a user's profile by their unique ID. This is a self-service endpoint.
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} response.UserProfileResponse "User profile retrieved successfully"
// @Failure 400 {object} apperror.ErrorResponse "Invalid user ID format"
// @Failure 404 {object} apperror.ErrorResponse "User not found"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /users/{id}/profile [get]
func (h *UserHandler) GetUserProfile(w http.ResponseWriter, r *http.Request) error {
	userID, err := h.extractUserIDFromPath(r.URL.Path, "/users/")
	if err != nil {
		return apperror.NewBadRequest("Invalid user ID format", err)
	}

	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		return err // Service layer already returns AppError
	}

	response.UserProfile(w, user)
	return nil
}

// UpdateUser handles PUT/PATCH /users/{id} (admin)
// @Summary Update a user by ID (Admin)
// @Description Update user details by their unique ID. This is an admin-only endpoint.
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param user body request.UpdateUserRequest true "User update request"
// @Success 200 {object} response.UserResponse "User updated successfully"
// @Failure 400 {object} apperror.ErrorResponse "Invalid request or user ID format"
// @Failure 404 {object} apperror.ErrorResponse "User not found"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /users/{id} [put]
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) error {
	userID, err := h.extractUserIDFromPath(r.URL.Path, "/users/")
	if err != nil {
		return apperror.NewBadRequest("Invalid user ID format", err)
	}

	var req request.UpdateUserRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		return apperror.NewBadRequest("Invalid JSON format", err)
	}

	if err := req.Validate(); err != nil {
		return apperror.NewValidation("Validation failed", nil, err)
	}

	updates := req.ToMap()
	if len(updates) == 0 {
		return apperror.NewBadRequest("No fields to update", nil)
	}

	user, err := h.userService.UpdateUser(userID, updates)
	if err != nil {
		return err // Service layer already returns AppError
	}

	response.UserUpdated(w, user)
	return nil
}

// UpdateUserProfile handles PUT/PATCH /users/{id}/profile (self-service)
// @Summary Update user profile by ID (Self-service)
// @Description Update details of a user's profile by their unique ID. This is a self-service endpoint.
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param profile body request.UpdateUserProfileRequest true "User profile update request"
// @Success 200 {object} response.UserProfileResponse "User profile updated successfully"
// @Failure 400 {object} apperror.ErrorResponse "Invalid request or user ID format"
// @Failure 404 {object} apperror.ErrorResponse "User not found"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /users/{id}/profile [put]
func (h *UserHandler) UpdateUserProfile(w http.ResponseWriter, r *http.Request) error {
	userID, err := h.extractUserIDFromPath(r.URL.Path, "/users/")
	if err != nil {
		return apperror.NewBadRequest("Invalid user ID format", err)
	}

	var req request.UpdateUserProfileRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		return apperror.NewBadRequest("Invalid JSON format", err)
	}

	if err := req.Validate(); err != nil {
		return apperror.NewValidation("Validation failed", nil, err)
	}

	updates := req.ToMap()
	if len(updates) == 0 {
		return apperror.NewBadRequest("No fields to update", nil)
	}

	user, err := h.userService.UpdateUser(userID, updates)
	if err != nil {
		return err // Service layer already returns AppError
	}

	response.UserProfile(w, user)
	return nil
}

// DeleteUser handles DELETE /users/{id}
// @Summary Delete a user by ID
// @Description Delete a user by their unique ID.
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 204 "No Content"
// @Failure 400 {object} apperror.ErrorResponse "Invalid user ID format"
// @Failure 404 {object} apperror.ErrorResponse "User not found"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /users/{id} [delete]
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) error {
	userID, err := h.extractUserIDFromPath(r.URL.Path, "/users/")
	if err != nil {
		return apperror.NewBadRequest("Invalid user ID format", err)
	}

	if err := h.userService.DeleteUser(userID); err != nil {
		return err // Service layer already returns AppError
	}

	response.UserDeleted(w)
	return nil
}

// ListUsers handles GET /users
// @Summary List all users
// @Description Get a list of all users, with optional pagination and search.
// @Tags users
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param pageSize query int false "Number of items per page" default(10)
// @Param search query string false "Search term for users"
// @Success 200 {object} response.UserListResponse "List of users retrieved successfully"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /users [get]
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) error {
	query := request.ParseUserListQuery(r)

	var users []*entity.User
	var total int64
	var err error

	if query.Search != "" {
		users, total, err = h.userService.SearchUsers(query.Search, query.Page, query.PageSize)
	} else {
		users, total, err = h.userService.ListUsers(query.Page, query.PageSize)
	}

	if err != nil {
		return err // Service layer already returns AppError
	}

	response.UserList(w, users, query.Page, query.PageSize, total)
	return nil
}

// ChangePassword handles POST /users/{id}/change-password
// @Summary Change user password
// @Description Change the password for a specific user.
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param password body request.ChangePasswordRequest true "Change password request"
// @Success 200 {object} response.SuccessResponse "Password changed successfully"
// @Failure 400 {object} apperror.ErrorResponse "Invalid request or user ID format"
// @Failure 401 {object} apperror.ErrorResponse "Unauthorized"
// @Failure 404 {object} apperror.ErrorResponse "User not found"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /users/{id}/change-password [post]
func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) error {
	userID, err := h.extractUserIDFromPath(r.URL.Path, "/users/")
	if err != nil {
		return apperror.NewBadRequest("Invalid user ID format", err)
	}

	var req request.ChangePasswordRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		return apperror.NewBadRequest("Invalid JSON format", err)
	}

	if err := req.Validate(); err != nil {
		return apperror.NewValidation("Validation failed", nil, err)
	}

	if err := h.userService.ChangePassword(userID, req.CurrentPassword, req.NewPassword); err != nil {
		return err // Service layer already returns AppError
	}

	response.Success(w, "Password changed successfully", nil)
	return nil
}



// BulkUserAction handles POST /users/bulk-action
// @Summary Perform bulk actions on users
// @Description Activate, deactivate, or delete multiple users in a single request.
// @Tags users
// @Accept json
// @Produce json
// @Param bulkAction body request.BulkUserActionRequest true "Bulk user action request"
// @Success 200 {object} response.BulkUserActionResponse "Bulk action completed"
// @Failure 400 {object} apperror.ErrorResponse "Invalid request"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /users/bulk-action [post]
func (h *UserHandler) BulkUserAction(w http.ResponseWriter, r *http.Request) error {
	var req request.BulkUserActionRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		return apperror.NewBadRequest("Invalid JSON format", err)
	}

	if err := req.Validate(); err != nil {
		return apperror.NewValidation("Validation failed", nil, err)
	}

	bulkResponse := response.NewBulkUserActionResponse(req.Action, len(req.UserIDs))

	for _, userIDStr := range req.UserIDs {
		userID, err := uuid.Parse(userIDStr)
		if err != nil {
			bulkResponse.AddError(uuid.Nil, fmt.Sprintf("Invalid user ID: %s", userIDStr))
			continue
		}

		var actionErr error
		switch req.Action {
		case "activate":
			actionErr = h.activateUser(userID)
		case "deactivate":
			actionErr = h.deactivateUser(userID)
		case "delete":
			actionErr = h.userService.DeleteUser(userID)
		}

		if actionErr != nil {
			bulkResponse.AddError(userID, actionErr.Error())
		} else {
			bulkResponse.AddSuccess(userID, fmt.Sprintf("User %s successfully", req.Action+"d"))
		}
	}

	response.BulkActionCompleted(w, bulkResponse)
	return nil
}

// ImportUsers handles POST /users/import
// @Summary Import users
// @Description Import users from a provided list, with options for dry run and updating existing users.
// @Tags users
// @Accept json
// @Produce json
// @Param importRequest body request.UserImportRequest true "User import request"
// @Success 200 {object} response.UserImportResponse "User import completed"
// @Failure 400 {object} apperror.ErrorResponse "Invalid request"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /users/import [post]
func (h *UserHandler) ImportUsers(w http.ResponseWriter, r *http.Request) error {
	var req request.UserImportRequest
	if err := request.DecodeJSON(r, &req); err != nil {
		return apperror.NewBadRequest("Invalid JSON format", err)
	}

	if err := req.Validate(); err != nil {
		return apperror.NewValidation("Validation failed", nil, err)
	}

	importResponse := response.NewUserImportResponse(req.DryRun)

	for i, userData := range req.Data {
		if err := userData.Validate(); err != nil {
			importResponse.AddError(i+1, userData.Email, "validation", err.Error())
			continue
		}

		if req.DryRun {
			// Dry run - just validate without creating
			if _, err := h.userService.GetUserByEmail(userData.Email); err == nil {
				if req.Options.UpdateExisting {
					importResponse.AddUpdated(userData.Email, uuid.Nil)
				} else {
					importResponse.AddError(i+1, userData.Email, "email", "Email already exists")
				}
			} else {
				importResponse.AddCreated(userData.Email, uuid.Nil)
			}
			continue
		}

		// Check if user exists
		existingUser, _ := h.userService.GetUserByEmail(userData.Email)

		if existingUser != nil {
			if req.Options.UpdateExisting {
				// Update existing user
				updates := map[string]interface{}{
					"username":   userData.Username,
					"first_name": userData.FirstName,
					"last_name":  userData.LastName,
				}

				if updatedUser, err := h.userService.UpdateUser(existingUser.ID, updates); err != nil {
					importResponse.AddError(i+1, userData.Email, "update", err.Error())
				} else {
					importResponse.AddUpdated(userData.Email, updatedUser.ID)
				}
			} else {
				importResponse.AddError(i+1, userData.Email, "email", "Email already exists")
			}
		} else {
			// Create new user
			newUser, err := h.userService.CreateUser(userData.Email, userData.Username, userData.Password, userData.FirstName, userData.LastName)
			if err != nil {
				importResponse.AddError(i+1, userData.Email, "create", err.Error())
				continue
			}

			// Update additional fields
			if userData.FirstName != "" || userData.LastName != "" {
				updates := make(map[string]interface{})
				if userData.FirstName != "" {
					updates["first_name"] = userData.FirstName
				}
				if userData.LastName != "" {
					updates["last_name"] = userData.LastName
				}
				if _, err := h.userService.UpdateUser(newUser.ID, updates); err != nil {
					log.Printf("Error updating new user's additional fields during import: %v", err)
				}
			}

			importResponse.AddCreated(userData.Email, newUser.ID)

			// TODO: Send welcome email if requested
			// if req.Options.SendWelcomeEmail {
			//     h.sendWelcomeEmail(newUser)
			// }
		}
	}

	response.ImportCompleted(w, importResponse)
	return nil
}

// ExportUsers handles GET /users/export
// @Summary Export users
// @Description Export user data in various formats (CSV, JSON).
// @Tags users
// @Accept json
// @Produce application/json, text/csv
// @Param format query string false "Export format (csv, json)" default(csv)
// @Success 200 {file} string "Users exported successfully"
// @Failure 400 {object} apperror.ErrorResponse "Invalid format"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /users/export [get]
func (h *UserHandler) ExportUsers(w http.ResponseWriter, r *http.Request) error {
	query := request.ParseUserExportQuery(r)

	// Get users based on filters
	users, _, err := h.userService.ListUsers(1, 10000) // Large limit for export
	if err != nil {
		return err // Service layer already returns AppError
	}

	switch query.Format {
	case "csv":
		h.exportUsersCSV(w, users)
	case "json":
		h.exportUsersJSON(w, users)
	case "excel":
		return apperror.NewBadRequest("Excel export not implemented yet", nil)
	default:
		h.exportUsersCSV(w, users) // Default to CSV
	}
	return nil
}

// GetUserByEmail handles GET /users/email/{email}
// @Summary Get user by email
// @Description Get user details by their email address.
// @Tags users
// @Accept json
// @Produce json
// @Param email path string true "User Email"
// @Success 200 {object} response.UserResponse "User retrieved successfully"
// @Failure 400 {object} apperror.ErrorResponse "Email is required"
// @Failure 404 {object} apperror.ErrorResponse "User not found"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /users/email/{email} [get]
func (h *UserHandler) GetUserByEmail(w http.ResponseWriter, r *http.Request) error {
	email := strings.TrimPrefix(r.URL.Path, "/users/email/")
	if email == "" {
		return apperror.NewBadRequest("Email is required", nil)
	}

	user, err := h.userService.GetUserByEmail(email)
	if err != nil {
		return err // Service layer already returns AppError
	}

	userResponse := response.NewUserResponse(user)
	response.Success(w, "User retrieved successfully", userResponse)
	return nil
}

// GetUserByUsername handles GET /users/username/{username}
// @Summary Get user by username
// @Description Get user details by their username.
// @Tags users
// @Accept json
// @Produce json
// @Param username path string true "Username"
// @Success 200 {object} response.UserResponse "User retrieved successfully"
// @Failure 400 {object} apperror.ErrorResponse "Username is required"
// @Failure 404 {object} apperror.ErrorResponse "User not found"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /users/username/{username} [get]
func (h *UserHandler) GetUserByUsername(w http.ResponseWriter, r *http.Request) error {
	username := strings.TrimPrefix(r.URL.Path, "/users/username/")
	if username == "" {
		return apperror.NewBadRequest("Username is required", nil)
	}

	user, err := h.userService.GetUserByUsername(username)
	if err != nil {
		return err // Service layer already returns AppError
	}

	userResponse := response.NewUserResponse(user)
	response.Success(w, "User retrieved successfully", userResponse)
	return nil
}

// GetUserStats handles GET /users/stats
// @Summary Get user statistics
// @Description Retrieve various statistics about users.
// @Tags users
// @Accept json
// @Produce json
// @Success 200 {object} response.UserSummaryResponse "User statistics retrieved successfully"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /users/stats [get]
func (h *UserHandler) GetUserStats(w http.ResponseWriter, r *http.Request) error {
	// TODO: Implement user statistics
	// This would typically aggregate data from the database

	stats := &response.UserSummaryResponse{
		TotalUsers:    150,
		ActiveUsers:   120,
		InactiveUsers: 30,
		AdminUsers:    5,
		NewUsersToday: 3,
		NewUsersWeek:  15,
		NewUsersMonth: 45,
	}

	response.Success(w, "User statistics retrieved successfully", stats)
	return nil
}

// GetMyProfile handles GET /api/v1/profile (authenticated user)
// @Summary Get authenticated user's profile
// @Description Retrieve the profile details of the currently authenticated user.
// @Tags users
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} response.UserProfileResponse "User profile retrieved successfully"
// @Failure 401 {object} apperror.ErrorResponse "Unauthorized"
// @Failure 500 {object} apperror.ErrorResponse "Internal server error"
// @Router /api/v1/profile [get]
func (h *UserHandler) GetMyProfile(w http.ResponseWriter, r *http.Request) error {
	userID, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if !ok {
		return apperror.NewInternalServer("Failed to get user ID from context", nil)
	}

	user, err := h.userService.GetUserByID(userID)
	if err != nil {
		return err // Service layer already returns AppError
	}

	response.UserProfile(w, user)
	return nil
}

// Helper methods

func (h *UserHandler) extractUserIDFromPath(path, prefix string) (uuid.UUID, error) {
	idStr := strings.TrimPrefix(path, prefix)
	// Handle paths like /users/{id}/action
	idStr = strings.Split(idStr, "/")[0]

	return uuid.Parse(idStr)
}

func (h *UserHandler) activateUser(userID uuid.UUID) error {
	updates := map[string]interface{}{"is_active": true}
	_, err := h.userService.UpdateUser(userID, updates)
	return err
}

func (h *UserHandler) deactivateUser(userID uuid.UUID) error {
	updates := map[string]interface{}{"is_active": false}
	_, err := h.userService.UpdateUser(userID, updates)
	return err
}

func (h *UserHandler) exportUsersCSV(w http.ResponseWriter, users []*entity.User) {
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=users_%s.csv",
		time.Now().Format("2006-01-02")))

	writer := csv.NewWriter(w)
	defer writer.Flush()

	// Write header
	headers := []string{"ID", "Email", "Username", "First Name", "Last Name", "Is Active", "Is Admin", "Created At"}
	if err := writer.Write(headers); err != nil {
		log.Printf("Error writing CSV headers: %v", err)
		return
	}

	// Write data
	for _, user := range users {
		record := []string{
			user.ID.String(),
			user.Email,
			user.Username,
			user.FirstName,
			user.LastName,
			strconv.FormatBool(user.IsActive),
			strconv.FormatBool(user.IsAdmin),
			user.CreatedAt.Format(time.RFC3339),
		}
		if err := writer.Write(record); err != nil {
			log.Printf("Error writing CSV record for user %s: %v", user.ID.String(), err)
		}
	}

	// Create export response metadata
	exportResponse := &response.UserExportResponse{
		Format:     "csv",
		TotalUsers: len(users),
		Filename:   fmt.Sprintf("users_%s.csv", time.Now().Format("2006-01-02")),
		ExportedAt: time.Now(),
	}

	// Log the export (in a real app, you might want to store this in DB)
	_ = exportResponse
}

func (h *UserHandler) exportUsersJSON(w http.ResponseWriter, users []*entity.User) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=users_%s.json",
		time.Now().Format("2006-01-02")))

	userResponses := make([]*response.UserResponse, len(users))
	for i, user := range users {
		userResponses[i] = response.NewUserResponse(user)
	}

	exportData := map[string]interface{}{
		"exported_at": time.Now(),
		"total_users": len(users),
		"users":       userResponses,
	}

	if err := json.NewEncoder(w).Encode(exportData); err != nil {
		log.Printf("Error encoding JSON for user export: %v", err)
	}
}
