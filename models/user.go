package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Role string

const (
	Admin   Role = "admin"
	Manager Role = "manager"
	Member  Role = "member"
)

type UserStatus string

const (
	Active      UserStatus = "active"
	Deactivated UserStatus = "deactivated"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	Role            Role       `json:"role" db:",default"`
	Status          UserStatus `json:"status" db:",default"`
	Timezone        string     `json:"timezone" db:",default"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func (u *User) IsAdmin() bool {
	return u.Role == Admin
}

func (u *User) CanEditAnyRecord() bool {
	return u.Role == Admin || u.Role == Manager
}
