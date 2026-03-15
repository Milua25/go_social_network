package sqlconnect

import (
	"context"
	"database/sql"

	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/models"
)

type executiveStorage struct {
	db *sql.DB
}

func (s *executiveStorage) Create(ctx context.Context, executive *models.Executive) error {
	return nil
}
