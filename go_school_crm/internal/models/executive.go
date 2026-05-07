package models

import (
	"database/sql"
	"time"
)

type Executive struct {
	ID                    string         `json:"id" db:"id,omitempty"`
	FirstName             string         `json:"first_name,omitempty" db:"first_name,omitempty" validate:"required"`
	LastName              string         `json:"last_name,omitempty" db:"last_name,omitempty"  validate:"required"`
	Email                 string         `json:"email,omitempty" db:"email,omitempty"           validate:"required,email"`
	Username              string         `json:"username,omitempty" db:"username,omitempty"     validate:"required,min=3,max=50"`
	Password              string         `json:"password,omitempty" db:"password,omitempty"     validate:"required,min=8"`
	InactiveStatus        bool           `json:"inactive_status,omitempty" db:"inactive_status,omitempty"`
	Role                  string         `json:"role,omitempty" db:"role,omitempty"             validate:"required,min=3,max=50"`
	PasswordChangedAt     sql.NullString `json:"password_changed_at,omitempty" db:"password_changed_at,omitempty"`
	PasswordResetCode     sql.NullString `json:"password_reset_code,omitempty" db:"password_reset_code,omitempty"`
	PasswordCodeExpiresAt sql.NullString `json:"password_code_expires_at,omitempty" db:"password_code_expires_at,omitempty"`
	UserCreatedAt         sql.NullString `json:"user_created_at,omitempty" db:"user_created_at,omitempty"`
	CreatedAt             time.Time      `json:"created_at,omitempty" db:"created_at,omitempty"`
	UpdatedAt             time.Time      `json:"updated_at,omitempty" db:"updated_at,omitempty"`
	Age                   int            `json:"age,omitempty" db:"age,omitempty"               validate:"required,gt=0,lt=100"`
}

type ExecutiveFilter struct {
	FirstName      string `json:"first_name,omitempty"`
	LastName       string `json:"last_name,omitempty"`
	Subject        string `json:"subject,omitempty"`
	Email          string `json:"email,omitempty"`
	Role           string `json:"role,omitempty"`
	Age            int    `json:"age,omitempty"`
	InactiveStatus *bool  `json:"inactive_status,omitempty"`
	UserCreatedAt  string `json:"user_created_at,omitempty"`
}

type ExecutiveSortParams struct {
	SortBy []string `json:"sort_by,omitempty"`
	Limit  int      `json:"limit,omitempty"`
	Offset int      `json:"offset,omitempty"`
}
