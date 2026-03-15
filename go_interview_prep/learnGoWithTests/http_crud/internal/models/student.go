package models

import (
	"log/slog"
	"strconv"
	"time"
)

type Student struct {
	ID        int       `json:"id"`
	FirstName string    `json:"first_name,omitempty"`
	LastName  string    `json:"last_name,omitempty"`
	Email     string    `json:"email,omitempty"`
	Password  string    `json:"password,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
	Age       int       `json:"age,omitempty"`
	Class     string    `json:"class,omitempty"`
}

type StudentFilter struct {
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	Email     string `json:"email,omitempty"`
	Class     string `json:"class,omitempty"`
}

type StudentSortParams struct {
	SortBy []string `json:"sort_by,omitempty"`
	Limit  int      `json:"limit,omitempty"`
	Offset int      `json:"offset,omitempty"`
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
