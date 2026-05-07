// package handlers
package handlers

import (
	"log/slog"

	"github.com/Milua25/go_school_crm/internal/config"
	"github.com/Milua25/go_school_crm/internal/repository/sqlconnect"
	"github.com/go-playground/validator/v10"
)

type Dependencies struct {
	Store     sqlconnect.Storage
	Validate  *validator.Validate
	Logger    *slog.Logger
	JWTConfig config.JWTConfig // value type, cannot be nil
}
