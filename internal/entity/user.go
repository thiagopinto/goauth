package entity

import (
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"gorm.io/gorm"
)

// StringArray is a custom type for handling string arrays as JSONB in GORM
type StringArray []string

// Value implements the driver.Valuer interface.
func (sa StringArray) Value() (driver.Value, error) {
	if sa == nil {
		return nil, nil
	}
	return json.Marshal(sa)
}

// Scan implements the sql.Scanner interface.
func (sa *StringArray) Scan(value interface{}) error {
	if value == nil {
		*sa = StringArray{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, sa)
}

// User represents a user in the system
type User struct {
	ID        uuid.UUID `gorm:"type:uuid;primary_key;default:gen_random_uuid()" json:"id"`
	Email     string    `gorm:"uniqueIndex;not null;size:255" json:"email" validate:"required,email"`
	Username  string    `gorm:"uniqueIndex;not null;size:100" json:"username" validate:"required,min=3,max=50"`
	Password  string    `gorm:"not null;size:255" json:"-"` // JSON omit for security
	FirstName string    `gorm:"size:100" json:"first_name" validate:"max=100"`
	LastName  string    `gorm:"size:100" json:"last_name" validate:"max=100"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	IsAdmin   bool      `gorm:"default:false" json:"is_admin"`
	Roles     StringArray  `gorm:"type:jsonb" json:"roles"` // Roles for authorization, stored as JSONB

	// Timestamps
	CreatedAt time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"` // Soft delete

	// Profile fields
	Avatar      *string    `gorm:"size:500" json:"avatar,omitempty"`
	Bio         *string    `gorm:"type:text" json:"bio,omitempty"`
	Phone       *string    `gorm:"size:20" json:"phone,omitempty"`
	DateOfBirth *time.Time `json:"date_of_birth,omitempty"`

	// Authentication fields
	EmailVerifiedAt   *time.Time `json:"email_verified_at,omitempty"`
	LastLoginAt       *time.Time `json:"last_login_at,omitempty"`
	PasswordChangedAt *time.Time `json:"password_changed_at,omitempty"`

	// Verification and Reset fields
	VerificationToken          *string    `gorm:"index" json:"-"`
	VerificationTokenExpiresAt *time.Time `json:"-"`

	PasswordResetToken          *string    `gorm:"index" json:"-"`
	PasswordResetTokenExpiresAt *time.Time `json:"-"`
}

// TableName specifies the table name for GORM
func (User) TableName() string {
	return "users"
}

// BeforeCreate GORM hook - executed before creating
func (u *User) BeforeCreate(tx *gorm.DB) error {
	// Generate UUID if not set
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}

	// Hash password if provided
	if u.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		u.Password = string(hashedPassword)
		now := time.Now()
		u.PasswordChangedAt = &now
	}

	// Set default role if none provided
	if len(u.Roles) == 0 {
		u.Roles = []string{"user"}
	}

	return nil
}

// BeforeUpdate GORM hook - executed before updating
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	// Hash password if changed
	if tx.Statement.Changed("Password") && u.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		u.Password = string(hashedPassword)
		now := time.Now()
		u.PasswordChangedAt = &now
	}

	return nil
}

// GenerateVerificationToken generates a new random token for email verification
func (u *User) GenerateVerificationToken() error {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return err
	}
	token := hex.EncodeToString(bytes)
	u.VerificationToken = &token
	
	expiresAt := time.Now().Add(24 * time.Hour) // Token valid for 24 hours
	u.VerificationTokenExpiresAt = &expiresAt

	return nil
}

// GeneratePasswordResetToken generates a new random token for password reset
func (u *User) GeneratePasswordResetToken() error {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return err
	}
	token := hex.EncodeToString(bytes)
	u.PasswordResetToken = &token
	
	expiresAt := time.Now().Add(1 * time.Hour) // Token valid for 1 hour
	u.PasswordResetTokenExpiresAt = &expiresAt

	return nil
}

// CheckPassword verifies if the provided password matches the stored hash
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}

// SetPassword hashes and sets the user password
func (u *User) SetPassword(password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	now := time.Now()
	u.PasswordChangedAt = &now
	return nil
}

// IsEmailVerified checks if user email is verified
func (u *User) IsEmailVerified() bool {
	return u.EmailVerifiedAt != nil
}

// MarkEmailAsVerified marks the user email as verified
func (u *User) MarkEmailAsVerified() {
	now := time.Now()
	u.EmailVerifiedAt = &now
	u.VerificationToken = nil
	u.VerificationTokenExpiresAt = nil
}

// UpdateLastLogin updates the last login timestamp
func (u *User) UpdateLastLogin() {
	now := time.Now()
	u.LastLoginAt = &now
}

// GetFullName returns the full name of the user
func (u *User) GetFullName() string {
	if u.FirstName == "" && u.LastName == "" {
		return u.Username
	}
	return u.FirstName + " " + u.LastName
}

// HasRole checks if the user has a specific role
func (u *User) HasRole(role string) bool {
	for _, r := range u.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(user *User) error
	GetByID(id uuid.UUID) (*User, error)
	GetByEmail(email string) (*User, error)
	GetByUsername(username string) (*User, error)
	GetByVerificationToken(token string) (*User, error)
	GetByPasswordResetToken(token string) (*User, error)
	Update(user *User) error
	Delete(id uuid.UUID) error
	List(offset, limit int) ([]*User, error)
	Count() (int64, error)
	SearchByEmailOrUsername(query string, offset, limit int) ([]*User, error)
}


	type UserService interface {
	CreateUser(email, username, password, firstName, lastName string) (*User, error)
	GetUserByID(id uuid.UUID) (*User, error)
	GetUserByEmail(email string) (*User, error)
	GetUserByUsername(username string) (*User, error)
	UpdateUser(id uuid.UUID, updates map[string]interface{}) (*User, error)
	ChangePassword(id uuid.UUID, oldPassword, newPassword string) error
	DeleteUser(id uuid.UUID) error
	ListUsers(page, pageSize int) ([]*User, int64, error)
	SearchUsers(query string, page, pageSize int) ([]*User, int64, error)
	AuthenticateUser(emailOrUsername, password string) (*User, error)
	VerifyEmail(token string) (*User, error)
	RequestPasswordReset(email string) error
	ResetPassword(token, newPassword string) error
}

