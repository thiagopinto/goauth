package service

import "github.com/thiagopinto/goauth/internal/entity"

type EmailService interface {
	SendVerificationEmail(user *entity.User, token string) error
	SendPasswordResetEmail(user *entity.User, token string) error
}
