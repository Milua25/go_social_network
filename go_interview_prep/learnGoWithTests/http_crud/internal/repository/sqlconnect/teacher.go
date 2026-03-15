package sqlconnect

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"reflect"
	"strconv"
	"time"

	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/models"
	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/pkg/utils"
)

const (
	QueryDurationTime = 10 * time.Second
	TeacherColumns    = "id, first_name, last_name, email, subject, class, created_at, updated_at"
)

type teacherStorage struct {
	db *sql.DB
}

var (
	ErrTeacherNotFound    = errors.New("teacher not found")
	ErrDuplicateEmail    = errors.New("a teacher with that email already exists")
	ErrDuplicateFirstName = errors.New("a teacher with that first name already exists")
	ErrDuplicateLastName = errors.New("a teacher with that last name already exists")
)

// func (s *teacherStorage) validate() error {
// 	s.validator = validator.New()
// 	return s.validator
// }

func (s *teacherStorage) Create(ctx context.Context, teacher *models.Teacher) error {
	log.Println("Creating teacher:", s)

	// validate := validator.New()
	// validErr := s.validate()
	// if validErr != nil {
	// 	return fmt.Errorf("error validating teacher: %w", validErr)
	// }

	// prepare the query
	query := `
		INSERT INTO teachers (first_name, last_name, email, subject, class)
		VALUES (?, ?, ?, ?, ?) RETURNING id, created_at, updated_at
		`
	// set the timeout for the query
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	// execute the query with tx
	err := WithTx(ctx, s.db, func(tx *sql.Tx) error {
		// query row context with tx
		var created_at, updated_at []byte

		// execute the query
		err := tx.QueryRowContext(ctx, query, teacher.FirstName, teacher.LastName, teacher.Email, teacher.Subject, teacher.Class).Scan(&teacher.ID, &created_at, &updated_at)
		// if there is an error and it is not because there are no rows, return an error
		if err != nil && err != sql.ErrNoRows {
			return fmt.Errorf("error creating teacher: %w", err)
		}
		teacher.CreatedAt, teacher.UpdatedAt, err = utils.ConvertToTime(created_at, updated_at)
		if err != nil {
			return fmt.Errorf("error converting to time: %w", err)
		}
		return nil
	})
	return err // return the teacher with the id and created at
}

func (s *teacherStorage) GetAll(ctx context.Context, filter *models.TeacherFilter, sortParams *models.TeacherSortParams) ([]*models.Teacher, error) {
	log.Println("Getting all teachers")
	// prepare the query and use the WHERE 1=1 to avoid the if statements
	query := `
	SELECT ` + TeacherColumns + ` FROM teachers WHERE 1=1
	`

	// create a slice of arguments
	args, query := utils.AddFilters(filter, query)

	query = utils.AddSortParams(sortParams, query, "teachers")

	log.Println("Query after filters and sort params:", query)
	log.Println("Args after filters and sort params:", args)

	// if filter.Subject != "" {
	// 	if len(args) == 0 {
	// 		query += " WHERE"
	// 	} else {
	// 		query += " AND"
	// 	}
	// 	query += " subject = ?"
	// 	args = append(args, filter.Subject)
	// }
	// if filter.Class != "" {
	// 	if len(args) == 0 {
	// 		query += " WHERE"
	// 	} else {
	// 		query += " AND"
	// 	}
	// 	query += " class = ?"
	// 	args = append(args, filter.Class)
	// }

	// set the timeout for the query
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()
	// create a slice of teachers
	teachersList := make([]*models.Teacher, 0)

	// execute the query with tx
	err := WithTx(ctx, s.db, func(tx *sql.Tx) error {
		// query row context with tx

		var created_at, updated_at []byte

		// execute the query
		rows, err := tx.QueryContext(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("error getting all teachers: %w", err)
		}

		defer rows.Close()

		// iterate over the rows
		for rows.Next() {
			var teacher models.Teacher
			// scan the row into the teacher
			err := rows.Scan(&teacher.ID, &teacher.FirstName, &teacher.LastName, &teacher.Email, &teacher.Subject, &teacher.Class, &created_at, &updated_at)
			if err != nil {
				return fmt.Errorf("error scanning teacher: %w", err)
			}
			teacher.CreatedAt, teacher.UpdatedAt, err = utils.ConvertToTime(created_at, updated_at)
			if err != nil {
				return fmt.Errorf("error converting to time: %w", err)
			}
			teachersList = append(teachersList, &teacher)
		}
		return nil
	})

	return teachersList, err
}

func (s *teacherStorage) GetById(ctx context.Context, id int) (*models.Teacher, error) {
	log.Println("Getting teacher by id:", id)
	// prepare the query
	query := `
	SELECT ` + TeacherColumns + `
	FROM teachers
	WHERE id = ?
	`

	// set the timeout for the query
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	// create a teacher
	var teacher models.Teacher

	// execute the query with tx
	err := WithTx(ctx, s.db, func(tx *sql.Tx) error {
		var created_at, updated_at []byte
		err := tx.QueryRowContext(ctx, query, id).Scan(&teacher.ID, &teacher.FirstName, &teacher.LastName, &teacher.Email, &teacher.Subject, &teacher.Class, &created_at, &updated_at)
		if err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("teacher by id %d: %w", id, ErrTeacherNotFound)
			}
			return fmt.Errorf("error getting teacher by id: %w", err)
		}

		teacher.CreatedAt, teacher.UpdatedAt, err = utils.ConvertToTime(created_at, updated_at)
		if err != nil {
			return fmt.Errorf("error converting to time: %w", err)
		}

		return nil

	})

	if err != nil {
		return nil, err
	}
	return &teacher, nil
}

func (s *teacherStorage) UpdateById(ctx context.Context, idInt int, updateTeacher *models.Teacher) error {
	log.Println("Updating teacher:", updateTeacher)
	updateQuery := `
		UPDATE teachers SET first_name = ?, last_name = ?, email = ?, class = ?, subject = ? WHERE id = ?
	`

	// set the timeout for the query
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	// get the existing teacher
	existingTeacher, err := s.GetById(ctx, idInt)
	if err != nil {
		return fmt.Errorf("error getting teacher by id: %w", err)
	}
	// check if the teacher id matches the id in the update teacher
	if existingTeacher.ID != updateTeacher.ID {
		return fmt.Errorf("teacher id does not match")
	}
	// update the existing teacher
	existingTeacher.FirstName = updateTeacher.FirstName
	existingTeacher.LastName = updateTeacher.LastName
	existingTeacher.Email = updateTeacher.Email
	existingTeacher.Class = updateTeacher.Class
	existingTeacher.Subject = updateTeacher.Subject

	// execute the query with tx
	err = WithTx(ctx, s.db, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, updateQuery, existingTeacher.FirstName, existingTeacher.LastName, existingTeacher.Email, existingTeacher.Class, existingTeacher.Subject, existingTeacher.ID)

		if err != nil {
			return fmt.Errorf("error updating teacher: %w", err)
		}
		return nil
	})
	return err
}

func (s *teacherStorage) PatchById(ctx context.Context, idInt int, patchTeacher map[string]interface{}) error {
	log.Println("Patching teacher:", patchTeacher)
	patchQuery := `
	    UPDATE teachers SET first_name = ?, last_name = ?, email = ?, class = ?, subject = ? WHERE id = ?
		`

	// set the timeout for the query
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	// get the existing teacher
	existingTeacher, err := s.GetById(ctx, idInt)
	if err != nil {
		return fmt.Errorf("error getting teacher by id: %w", err)
	}
	// iterate over the patch teacher
	for key, value := range patchTeacher {
		if !utils.IsValidTeacherField(key) {
			log.Println("Invalid teacher field:", key)
			continue
		}
		s, ok := value.(string)
		if !ok {
			log.Println("Patch field not a string:", key, "value:", value)
			continue
		}
		// update the existing teacher
		switch key {
		case "first_name":
			existingTeacher.FirstName = s
		case "last_name":
			existingTeacher.LastName = s
		case "email":
			existingTeacher.Email = s
		case "class":
			existingTeacher.Class = s
		case "subject":
			existingTeacher.Subject = s
		default:
			log.Println("Invalid teacher field:", key)
			continue
		}
	}
	// using reflect to update the existing teacher
	val := reflect.ValueOf(existingTeacher).Elem()
	fmt.Println("Value:", val.Type())

	for key, value := range patchTeacher {

		for i := 0; i < val.NumField(); i++ {
			fmt.Println("Reflect value:", key)
			if val.Type().Field(i).Tag.Get("json") == key {
				if val.Field(i).CanSet() {
					val.Field(i).Set(reflect.ValueOf(value).Convert(val.Field(i).Type()))
				}
			}
			// field := val.Type().Field(i)
			// fmt.Println("Field:", field.Name)
			// fmt.Println("Field type:", field.Type)
			// fmt.Println("Field value:", field.Index)
			// fmt.Println("Field tag:", field.Tag.Get("json"))
			// fmt.Println("Field offset:", field.Offset)
			// fmt.Println("Field index:", field.Index)
			// fmt.Println("Field anonymous:", field.Anonymous)
			// fmt.Println("Field pkgPath:", field.PkgPath)
			// fmt.Println("Field anonymous:", field.Anonymous)
		}

	}

	// execute the query with tx
	err = WithTx(ctx, s.db, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, patchQuery, existingTeacher.FirstName, existingTeacher.LastName, existingTeacher.Email, existingTeacher.Class, existingTeacher.Subject, existingTeacher.ID)

		if err != nil {
			return fmt.Errorf("error patching teacher: %w", err)
		}
		return nil
	})
	return err
}

func (s *teacherStorage) DeleteById(ctx context.Context, idInt int) error {
	log.Println("Deleting teacher:", idInt)
	deleteQuery := `
		DELETE FROM teachers WHERE id = ?
	`
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	err := WithTx(ctx, s.db, func(tx *sql.Tx) error {

		result, err := tx.ExecContext(ctx, deleteQuery, idInt)
		if err != nil {
			return fmt.Errorf("error deleting teacher: %w", err)
		}
		rowsAffected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("error getting rows affected: %w", err)
		}
		if rowsAffected == 0 {
			return fmt.Errorf("delete teacher: %w", ErrTeacherNotFound)
		}
		log.Println("ID:", idInt, "deleted successfully")
		log.Println("Rows affected:", rowsAffected)
		return nil
	})

	if err != nil {
		return fmt.Errorf("error deleting teacher: %w", err)
	}
	return nil
}

// patch a list of teachers by id
func (s *teacherStorage) PatchByIds(ctx context.Context, patchTeachers []map[string]interface{}) error {

	patchQuery := `UPDATE teachers SET first_name = ?, last_name = ?, email = ?, class = ?, subject = ? WHERE id = ?`

	// context
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	// execute the query with tx
	err := WithTx(ctx, s.db, func(tx *sql.Tx) error {

		// determine if the teacher exists for each teacher in the list
		for _, patchTeacher := range patchTeachers {
			log.Println("Patching teacher:", patchTeacher)
			log.Printf("id value: %#v (type %T)\n", patchTeacher["id"], patchTeacher["id"])

			var intId int

			id, ok := patchTeacher["id"]

			switch v := id.(type) {
			case int:
				intId = v
			case float64:
				intId = int(v)
			case string:
				parsedId, err := strconv.Atoi(v)
				if err != nil {
					log.Println("Invalid teacher id string:", v)
					continue
				}
				intId = parsedId
			default:
				log.Println("Invalid teacher id type:", patchTeacher["id"])
				continue
			}

			// intId, ok := id.(int)
			if !ok {
				return fmt.Errorf("invalid teacher id: %v", intId)
			}

			teacherExists, err := s.GetById(ctx, intId)
			log.Printf("Teacher exists for id %d: %#v\n", intId, teacherExists)

			if err != nil {
				return fmt.Errorf("error getting teacher by id: %w", err)
			}
			if teacherExists == nil {
				return fmt.Errorf("teacher with id %d: %w", intId, ErrTeacherNotFound)
			}

			// Apply updates for each teacher in the list using reflect
			teacherVal := reflect.ValueOf(teacherExists).Elem()
			teacherType := teacherVal.Type()

			for key, value := range patchTeacher {
				if key == "id" {
					continue
				}
				for i := 0; i < teacherVal.NumField(); i++ {
					field := teacherType.Field(i)
					if field.Tag.Get("json") == key+",omitempty" {
						log.Println("tag:", field.Tag.Get("json"))
						if teacherVal.CanSet() {
							teacherVal.Field(i).Set(reflect.ValueOf(value).Convert(teacherVal.Field(i).Type()))
						} else {
							log.Printf("Cannot set field %v to %v:", teacherVal.Type(), value)
						}
						break
					}
				}
			}
			_, err = tx.ExecContext(ctx, patchQuery, teacherExists.FirstName, teacherExists.LastName, teacherExists.Email, teacherExists.Class, teacherExists.Subject, teacherExists.ID)
			if err != nil {
				return fmt.Errorf("error patching teacher with id %d: %w", intId, err)
			}
			log.Printf("Teacher with id %d patched successfully\n", intId)
			log.Printf("Patched teacher data: %#v\n", teacherExists)
		}

		return nil
	})

	log.Println("Patch Query:", patchQuery)

	if err != nil {
		return fmt.Errorf("error patching teachers: %w", err)
	}
	return nil
}

// delete multiple teachers by ids
func (s *teacherStorage) DeleteByIds(ctx context.Context, deleteTeachers []map[string]interface{}) error {
	deleteQuery := `DELETE FROM teachers WHERE id = ?`

	// context
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	// execute the query with tx
	err := WithTx(ctx, s.db, func(tx *sql.Tx) error {
		// determine if the teacher exists for each teacher in the list
		for _, deleteTeacher := range deleteTeachers {
			log.Println("Deleting teacher:", deleteTeacher)
			log.Printf("id: value: %#v (type %T)\n", deleteTeacher["id"], deleteTeacher["id"])

			var intId int

			id, ok := deleteTeacher["id"]
			if !ok {
				log.Println("id key not found in deleteTeacher:", deleteTeacher)
				continue
			}

			switch v := id.(type) {
			case int:
				intId = v
			case float64:
				intId = int(v)
			case string:
				parsedId, err := strconv.Atoi(v)
				if err != nil {
					log.Println("Invalid teacher id string:", v)
					continue
				}
				intId = parsedId
			default:
				log.Println("Invalid teacher id type:", deleteTeacher["id"])
				continue
			}
			// check if the teacher exists using the same transaction
			var exists int
			err := tx.QueryRowContext(ctx, "SELECT 1 FROM teachers WHERE id = ?", intId).Scan(&exists)
			if err != nil {
				if err == sql.ErrNoRows {
					return fmt.Errorf("teacher with id %d: %w", intId, ErrTeacherNotFound)
				}
				return fmt.Errorf("error checking teacher by id: %w", err)
			}
			_, err = tx.ExecContext(ctx, deleteQuery, intId)
			if err != nil {
				return fmt.Errorf("error deleting teacher with id %d: %w", intId, err)
			}
		}
		return nil
	})
	return err
}
