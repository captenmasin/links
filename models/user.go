package models

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/mail"
)

type User struct {
	AIAPIKey        *crypt.Encrypted[string] `json:"-" db:"ai_api_key"`
	AIModel         string                   `json:"-" db:"ai_model,default"`
	AIEnabled       bool                     `json:"-" db:"ai_enabled,default"`
	ID              int64                    `json:"id"`
	Name            string                   `json:"name"`
	Email           string                   `json:"email"`
	EmailVerifiedAt *time.Time               `json:"email_verified_at"`
	Password        string                   `json:"-"`
	RememberToken   *string                  `json:"-"`
	Avatar          *[]byte                  `json:"-"`
	CreatedAt       time.Time                `json:"created_at"`
	UpdatedAt       time.Time                `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u User) MailAddress() mail.Address { return mail.Address{Name: u.Name, Email: u.Email} }

func (u User) AvatarURL() string {
	if u.Avatar == nil || len(*u.Avatar) == 0 {
		return ""
	}
	sum := sha256.Sum256(*u.Avatar)
	return fmt.Sprintf("/settings/avatar?v=%x", sum[:12])
}
