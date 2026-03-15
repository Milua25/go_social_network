package sqlconnect

import (
	"context"
	"database/sql"
	"log"

	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/models"
)

type Storage struct {
	// Students interface
	Students interface {
		Create(ctx context.Context, student *models.Student) error
		UpdateById(ctx context.Context, idInt int, updateStudent *models.Student) error
		GetAll(ctx context.Context, filter *models.StudentFilter, sortParams *models.StudentSortParams) ([]*models.Student, error)
		GetById(ctx context.Context, idInt int) (*models.Student, error)
		DeleteById(ctx context.Context, idInt int) error
		DeleteByIds(ctx context.Context, idInts []int) error
		PatchById(ctx context.Context, idInt int, patchStudent map[string]interface{}) error
	}
	Teachers interface {
		Create(ctx context.Context, teacher *models.Teacher) error
		GetAll(ctx context.Context, filter *models.TeacherFilter, sortParams *models.TeacherSortParams) ([]*models.Teacher, error)
		GetById(ctx context.Context, id int) (*models.Teacher, error)
		UpdateById(ctx context.Context, idInt int, updateTeacher *models.Teacher) error
		PatchById(ctx context.Context, idInt int, patchTeacher map[string]interface{}) error
		DeleteById(ctx context.Context, idInt int) error
		PatchByIds(ctx context.Context, patchTeachers []map[string]interface{}) error
		DeleteByIds(ctx context.Context, deleteTeachers []map[string]interface{}) error
	}
	Executives interface {
		Create(ctx context.Context, executive *models.Executive) error
	}
}

func NewStorage(db *sql.DB) Storage {
	return Storage{
		Students:   &studentStorage{db: db},
		Teachers:   &teacherStorage{db: db},
		Executives: &executiveStorage{db: db},
	}
}

// with transaction
func WithTx(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		log.Printf("Failed to begin transaction: %v", err)
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		log.Printf("Transaction rolled back due to error: %v", err)
		return err
	}

	return tx.Commit()
}
