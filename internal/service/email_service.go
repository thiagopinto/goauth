package service

import (
	"fmt"
	"net/smtp"

	"github.com/thiagopinto/goauth/internal/config"
	"github.com/thiagopinto/goauth/internal/entity"
)

// emailService implements the EmailService interface.
type emailService struct {
	cfg *config.EmailConfig
}

// NewEmailService creates a new EmailService.
func NewEmailService(cfg *config.EmailConfig) EmailService {
	return &emailService{cfg: cfg}
}

// SendVerificationEmail sends a verification email to the user.
func (s *emailService) SendVerificationEmail(user *entity.User, token string) error {
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	// In a real application, you would use an HTML template for the email.
	subject := "Subject: Verify your email address"
	verificationLink := fmt.Sprintf("http://localhost:8080/verify-email?token=%s", token)
	body := fmt.Sprintf("Hi %s,\n\nPlease verify your email address by clicking the link below:\n\n%s\n\nThanks,\nThe Team", user.Username, verificationLink)
	msg := []byte(subject + "\n" + body)

	auth := smtp.PlainAuth("", s.cfg.User, s.cfg.Password, s.cfg.Host)

	err := smtp.SendMail(addr, auth, s.cfg.From, []string{user.Email}, msg)
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}

// SendPasswordResetEmail sends a password reset email to the user.
func (s *emailService) SendPasswordResetEmail(user *entity.User, token string) error {
	addr := fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
	// In a real application, you would use an HTML template for the email.
	subject := "Subject: Password Reset Request"
	resetLink := fmt.Sprintf("http://localhost:3000/reset-password?token=%s", token) // Assuming a frontend reset page
	body := fmt.Sprintf("Hi %s,\n\nYou have requested a password reset. Please click the link below to reset your password:\n\n%s\n\nThis link is valid for 1 hour.\n\nThanks,\nThe Team", user.Username, resetLink)
	msg := []byte(subject + "\n" + body)

	auth := smtp.PlainAuth("", s.cfg.User, s.cfg.User, s.cfg.Host)

	err := smtp.SendMail(addr, auth, s.cfg.From, []string{user.Email}, msg)
	if err != nil {
		return fmt.Errorf("failed to send password reset email: %w", err)
	}

	return nil
}
