package models

import (
	"log/slog"
	"strconv"
	"time"
)

// Student represents a student in the system
type Student struct {
	ID        int       `json:"id" db:"id,omitempty"`
	FirstName string    `json:"first_name,omitempty" db:"first_name,omitempty" validate:"required"`
	LastName  string    `json:"last_name,omitempty" db:"last_name,omitempty"  validate:"required"`
	Email     string    `json:"email,omitempty" db:"email,omitempty"           validate:"required,email"`
	Password  string    `json:"password,omitempty" db:"password,omitempty"     validate:"required,min=8"`
	CreatedAt time.Time `json:"created_at,omitempty" db:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty" db:"updated_at,omitempty"`
	Age       int       `json:"age,omitempty" db:"age,omitempty"               validate:"required,gt=0,lt=100"`
	Class     string    `json:"class,omitempty" db:"class,omitempty"           validate:"required,min=3,max=50"`
}

type StudentFilter struct {
	FirstName string `json:"first_name,omitempty" db:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty" db:"last_name,omitempty"`
	Email     string `json:"email,omitempty" db:"email,omitempty"`
	Class     string `json:"class,omitempty" db:"class,omitempty"`
}

type StudentSortParams struct {
	SortBy []string `json:"sort_by,omitempty" db:"sort_by,omitempty"`
	Limit  int      `json:"limit,omitempty" db:"limit,omitempty"`
	Offset int      `json:"offset,omitempty" db:"offset,omitempty"`
}

func (s *Student) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", strconv.Itoa(s.ID)),
		slog.String("first_name", s.FirstName),
		slog.String("last_name", s.LastName),
		slog.String("email", s.Email),
		slog.String("class", s.Class),
		slog.String("age", strconv.Itoa(s.Age)),
	)
}
