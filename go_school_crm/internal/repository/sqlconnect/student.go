package sqlconnect

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"reflect"
	"strings"
	"time"

	"github.com/Milua25/go_school_crm/internal/apperrors"
	"github.com/Milua25/go_school_crm/internal/models"
	"github.com/Milua25/go_school_crm/pkg/utils"
)


type studentStorage struct {
	db     *sql.DB
	logger *slog.Logger
}

// Create Student Route
func (s *studentStorage) Create(ctx context.Context, student *models.Student) error {

	// prepare the query
	query := `
		INSERT INTO students (first_name, last_name, email, password, age, class)
		VALUES (?, ?, ?, ?, ?, ?) RETURNING id, created_at, updated_at
	`
	// set the timeout for the query
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	// execute the query with tx
	err := WithTx(ctx, s.db, s.logger, func(tx *sql.Tx) error {
		// ensure the class has a teacher before inserting the student
		var teacherCount int
		err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM teachers WHERE class = ?", student.Class).Scan(&teacherCount)
		if err != nil {
			return fmt.Errorf("error checking class teacher: %w", err)
		}
		if teacherCount == 0 {
			return apperrors.ErrClassHasNoTeacher
		}

		// query row context with tx
		var created_at, updated_at []byte
		// execute the query
		err = tx.QueryRowContext(ctx, query, student.FirstName, student.LastName, student.Email, student.Password, student.Age, student.Class).Scan(&student.ID, &created_at, &updated_at)
		if err != nil && err != sql.ErrNoRows {
			return fmt.Errorf("error creating student: %w", err)
		}
		if len(created_at) > 0 {
			student.CreatedAt, err = time.Parse("2006-01-02 15:04:05", string(created_at))
			if err != nil {
				return fmt.Errorf("error parsing created_at: %w", err)
			}
		}
		if len(updated_at) > 0 {
			student.UpdatedAt, err = time.Parse("2006-01-02 15:04:05", string(updated_at))
			if err != nil {
				return fmt.Errorf("error parsing updated_at: %w", err)
			}
		}
		return nil
	})
	return err
}

// GetById Route
func (s *studentStorage) GetById(ctx context.Context, idInt int) (*models.Student, error) {

	// prepare the query
	query := utils.GenerateQuery("get", nil, "students")
	if query == "" {
		return nil, fmt.Errorf("error generating query")
	}
	query = query + " AND id = ?"
	s.logger.Debug("get student by id", "query", query, "id", idInt)
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	// create a student
	var student models.Student

	// execute the query with tx
	err := WithTx(ctx, s.db, s.logger, func(tx *sql.Tx) error {
		var created_at, updated_at []byte
		err := tx.QueryRowContext(ctx, query, idInt).Scan(&student.ID, &student.FirstName, &student.LastName, &student.Email, &student.Password, &student.Age, &student.Class, &created_at, &updated_at)
		if err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("student by id %d: %w", idInt, apperrors.ErrStudentNotFound)
			}
			return fmt.Errorf("error getting student by id: %w", err)
		}
		student.CreatedAt, student.UpdatedAt, err = utils.ConvertToTime(created_at, updated_at)
		if err != nil {
			return fmt.Errorf("error converting to time: %w", err)
		}
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("error getting student by id: %w", err)
	}
	return &student, nil
}

// GetAll Route
func (s *studentStorage) GetAll(ctx context.Context, filter *models.StudentFilter, sortParams *models.StudentSortParams) ([]*models.Student, error) {
	s.logger.Debug("getting all students")

	// prepare the query
	query := utils.GenerateQuery("get", nil, "students")
	if query == "" {
		return nil, fmt.Errorf("error generating query")
	}

	// create a slice of arguments
	args, query := utils.AddFilters(filter, query)

	query = utils.AddSortParams(sortParams, query, "students")

	s.logger.Debug("students query", "query", query, "args", args)

	// set the timeout for the query
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	// create a slice of students
	studentsList := make([]*models.Student, 0)

	// execute the query with tx
	err := WithTx(ctx, s.db, s.logger, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("error getting all students: %w", err)
		}
		defer rows.Close()

		// iterate over the rows
		for rows.Next() {
			var student models.Student
			var created_at, updated_at []byte
			err := rows.Scan(&student.ID, &student.FirstName, &student.LastName, &student.Email, &student.Password, &student.Age, &student.Class, &created_at, &updated_at)
			if err != nil {
				return fmt.Errorf("error scanning student: %w", err)
			}
			student.CreatedAt, student.UpdatedAt, err = utils.ConvertToTime(created_at, updated_at)
			if err != nil {
				return fmt.Errorf("error converting to time: %w", err)
			}
			studentsList = append(studentsList, &student)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("error getting all students: %w", err)
	}
	return studentsList, nil
}

// UpdateById Route
func (s *studentStorage) UpdateById(ctx context.Context, idInt int, updateStudent *models.Student) error {

	// prepare the query
	query := utils.GenerateQuery("update", updateStudent, "students")
	s.logger.Debug("update student", "query", query)
	if query == "" {
		return fmt.Errorf("error generating query")
	}

	// set the timeout for the query
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	// execute the query with tx
	err := WithTx(ctx, s.db, s.logger, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, query, updateStudent.FirstName, updateStudent.LastName, updateStudent.Email, updateStudent.Password, updateStudent.Age, updateStudent.Class, idInt)
		if err != nil {
			return fmt.Errorf("error updating student: %w", err)
		}
		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("error getting rows affected: %w", err)
		}
		if rowsAffected == 0 {
			return fmt.Errorf("update student: %w", apperrors.ErrStudentNotFound)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("error updating student: %w", err)
	}
	return nil
}

// DeleteById Route
func (s *studentStorage) DeleteById(ctx context.Context, idInt int) error {

	// prepare the query
	query := utils.GenerateQuery("delete", nil, "students")
	if query == "" {
		return fmt.Errorf("error generating query")
	}
	query += " AND id = ?"

	// set the timeout for the query
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	// execute the query with tx
	err := WithTx(ctx, s.db, s.logger, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, query, idInt)
		if err != nil {
			return fmt.Errorf("error deleting student: %w", err)
		}
		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("error getting rows affected: %w", err)
		}
		if rowsAffected == 0 {
			return fmt.Errorf("delete student: %w", apperrors.ErrStudentNotFound)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("error deleting student: %w", err)
	}
	return nil
}

// DeleteByIds deletes students by the given IDs. Each ID is deleted with a separate
// DELETE statement. If any ID does not exist, returns apperrors.ErrStudentNotFound.
func (s *studentStorage) DeleteByIds(ctx context.Context, idInts []int) error {
	deleteQuery := "DELETE FROM students WHERE id = ?"
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	err := WithTx(ctx, s.db, s.logger, func(tx *sql.Tx) error {
		for _, idInt := range idInts {
			result, err := tx.ExecContext(ctx, deleteQuery, idInt)
			if err != nil {
				return fmt.Errorf("error deleting student %d: %w", idInt, err)
			}
			rowsAffected, err := result.RowsAffected()
			if err != nil {
				return fmt.Errorf("error getting rows affected: %w", err)
			}
			if rowsAffected == 0 {
				return fmt.Errorf("student id %d: %w", idInt, apperrors.ErrStudentNotFound)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("error deleting students: %w", err)
	}
	return nil
}

// PatchById applies a partial update to the student with the given id.
// patchStudent keys must be valid student fields (first_name, last_name, email, password, age, class).
func (s *studentStorage) PatchById(ctx context.Context, idInt int, patchStudent map[string]interface{}) error {
	patchQuery := `UPDATE students SET first_name = ?, last_name = ?, email = ?, password = ?, age = ?, class = ? WHERE id = ?`
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	existing, err := s.GetById(ctx, idInt)
	if err != nil {
		return fmt.Errorf("error getting student by id: %w", err)
	}

	val := reflect.ValueOf(existing).Elem()
	typ := val.Type()
	for key, value := range patchStudent {
		if key == "id" {
			continue
		}
		if !utils.IsValidStudentField(key) {
			continue
		}
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			jsonTag := field.Tag.Get("json")
			trimmedTag := strings.TrimSuffix(jsonTag, ",omitempty")
			if trimmedTag != key {
				continue
			}
			if !val.Field(i).CanSet() {
				continue
			}
			rv := reflect.ValueOf(value)
			targetType := val.Field(i).Type()
			if rv.Type().ConvertibleTo(targetType) {
				val.Field(i).Set(rv.Convert(targetType))
				break
			}
			// JSON unmarshals numbers as float64; convert to int for int fields
			if targetType.Kind() == reflect.Int && rv.Kind() == reflect.Float64 {
				val.Field(i).SetInt(int64(rv.Float()))
				break
			}
		}
	}

	err = WithTx(ctx, s.db, s.logger, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, patchQuery,
			existing.FirstName, existing.LastName, existing.Email, existing.Password, existing.Age, existing.Class, idInt)
		if err != nil {
			return fmt.Errorf("error patching student: %w", err)
		}
		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("error getting rows affected: %w", err)
		}
		if rowsAffected == 0 {
			return fmt.Errorf("patch student: %w", apperrors.ErrStudentNotFound)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("error patching student: %w", err)
	}
	return nil
}
