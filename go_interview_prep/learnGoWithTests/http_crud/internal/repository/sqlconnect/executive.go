package sqlconnect

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/models"
)

type executiveStorage struct {
	db     *sql.DB
	logger *slog.Logger
}

func (s *executiveStorage) Create(ctx context.Context, executive *models.Executive) error {
	return nil
}
