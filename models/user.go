package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// Roles enforced by middleware; deny by default.
const (
	RoleAdmin   = "admin"
	RoleTeacher = "teacher"
	RoleStudent = "student"
	RoleParent  = "parent"
)

type User struct {
	ID              int64      `json:"id"`
	PublicID        string     `json:"public_id" db:",uuid"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	Role            string     `json:"role"`
	ParentID        *int64     `json:"parent_id"`
	NikEnc          string     `json:"-"`
	PhoneEnc        string     `json:"-"`
	AddressEnc      string     `json:"-"`
	TotpSecretEnc   string     `json:"-"`
	TotpEnabled     bool       `json:"totp_enabled"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// Is reports whether the user holds one of the given roles.
func (u *User) Is(roles ...string) bool {
	for _, r := range roles {
		if u.Role == r {
			return true
		}
	}
	return false
}
