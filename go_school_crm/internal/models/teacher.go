package models

import (
	"log/slog"
	"strconv"
	"time"
)

type Teacher struct {
	ID        int       `json:"id,omitempty"`
	FirstName string    `json:"first_name,omitempty" validate:"required"`
	LastName  string    `json:"last_name,omitempty" validate:"required"`
	Email     string    `json:"email,omitempty" validate:"required,email"`
	Password  string    `json:"password,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
	Age       int       `json:"age,omitempty" validate:"gt=0,lt=100"`
	Subject   string    `json:"subject,omitempty" validate:"min=3,max=50"`
	Class     string    `json:"class,omitempty" validate:"min=3,max=50"`
}

type TeacherFilter struct {
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	Subject   string `json:"subject,omitempty"`
	Class     string `json:"class,omitempty"`
	Email     string `json:"email,omitempty"`
}

type TeacherSortParams struct {
	SortBy []string `json:"sort_by,omitempty"`
	Limit  int      `json:"limit,omitempty"`
	Offset int      `json:"offset,omitempty"`
}

func (t *Teacher) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", strconv.Itoa(t.ID)),
		slog.String("first_name", t.FirstName),
		slog.String("last_name", t.LastName),
		slog.String("email", t.Email),
		slog.String("subject", t.Subject),
		slog.String("class", t.Class),
	)
}
