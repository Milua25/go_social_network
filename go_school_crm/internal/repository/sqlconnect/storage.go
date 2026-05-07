package sqlconnect

import (
	"context"
	"database/sql"
	"log/slog"

	"github.com/Milua25/go_school_crm/internal/models"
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
		GetStudentIdByTeacherId(ctx context.Context, teacherId int) ([]models.Student, error)
	}
	Executives interface {
		Create(ctx context.Context, executive *models.Executive) error
		GetAll(ctx context.Context) ([]*models.Executive, error)
		GetByID(ctx context.Context, id int) (*models.Executive, error)
		GetByUsername(ctx context.Context, username string) (*models.Executive, error)
	}
}

func NewStorage(db *sql.DB, logger *slog.Logger) Storage {
	return Storage{
		Students:   &studentStorage{db: db, logger: logger},
		Teachers:   &teacherStorage{db: db, logger: logger},
		Executives: &executiveStorage{db: db, logger: logger},
	}
}

// WithTx runs fn inside a transaction. The logger is used for transaction lifecycle logs.
func WithTx(ctx context.Context, db *sql.DB, logger *slog.Logger, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		logger.Error("failed to begin transaction", "error", err)
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		logger.Error("transaction rolled back", "error", err)
		return err
	}
	return tx.Commit()
}
