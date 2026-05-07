package apperrors

import "errors"

var (
	// Teacher errors
	ErrTeacherNotFound        = errors.New("teacher not found")
	ErrTeacherDuplicateEmail  = errors.New("a teacher with that email already exists")
	ErrTeacherDuplicateFirstName = errors.New("a teacher with that first name already exists")
	ErrTeacherDuplicateLastName  = errors.New("a teacher with that last name already exists")

	// Student errors
	ErrStudentNotFound           = errors.New("student not found")
	ErrStudentDuplicateEmail     = errors.New("a student with that email already exists")
	ErrStudentDuplicateFirstName = errors.New("a student with that first name already exists")
	ErrStudentDuplicateLastName  = errors.New("a student with that last name already exists")
	ErrClassHasNoTeacher         = errors.New("no teacher is assigned to that class")

	// Executive errors
	ErrExecutiveNotFound          = errors.New("executive not found")
	ErrExecutiveDuplicateEmail    = errors.New("an executive with that email already exists")
	ErrExecutiveDuplicateUsername = errors.New("an executive with that username already exists")
)
