package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/Milua25/go_school_crm/internal/apperrors"
	"github.com/Milua25/go_school_crm/internal/repository/sqlconnect"
	"github.com/Milua25/go_school_crm/internal/seed"
	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

// This file is used to seed the database with some initial data for testing purposes.

func main() {
	// load the environment variables
	err := godotenv.Load()
	if err != nil {
		panic("Error loading .env file")
	}

	var (
		dbHost     = os.Getenv("DB_HOST")
		dbPort     = os.Getenv("DB_PORT")
		dbUser     = os.Getenv("DB_USER")
		dbPassword = os.Getenv("DB_PASSWORD")
		dbName     = os.Getenv("DB_NAME")
	)

	db_addr := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", dbUser, dbPassword, dbHost, dbPort, dbName)

	// create a slog logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	// connect to the database
	db, err := sqlconnect.ConnectDB(db_addr, 10, 5, "5s", logger)
	if err != nil {
		panic("Error connecting to database")
	}

	defer db.Close()

	// create a context with a timeout of 5 seconds
	ctx := context.Background()

	// check the connection
	err = sqlconnect.PingDB(ctx, db, logger)
	if err != nil {
		panic("Error pinging database")
	}

	// seed the teachers
	seedTeachers(ctx, db, logger)

	// seed the students
	seedStudents(ctx, db, logger)

	// seed the executives
	seedExecutives(ctx, db, logger)
}

func seedStudents(ctx context.Context, db *sql.DB, logger *slog.Logger) {

	seedStore := sqlconnect.NewStorage(db, logger)

	numberOfStudents := 0
	for _, student := range seed.StudentsSlice {
		err := seedStore.Students.Create(ctx, student)
		if err != nil {
			if errors.Is(err, apperrors.ErrStudentDuplicateEmail) {
				logger.Info(fmt.Sprintf("Student with email %s already exists, skipping...", student.Email))
				continue
			}
			if errors.Is(err, apperrors.ErrStudentDuplicateFirstName) {
				logger.Info(fmt.Sprintf("Student with first name %s already exists, skipping...", student.FirstName))
				continue
			}
			if errors.Is(err, apperrors.ErrStudentDuplicateLastName) {
				logger.Info(fmt.Sprintf("Student with last name %s already exists, skipping...", student.LastName))
				continue
			}
			logger.Error("Error creating student", "error", err)
		}
		numberOfStudents++
	}

	logger.Info(fmt.Sprintf("Successfully seeded %d students", numberOfStudents))
}

func seedExecutives(ctx context.Context, db *sql.DB, logger *slog.Logger) {
	seedStore := sqlconnect.NewStorage(db, logger)

	numberOfExecutives := 0
	for _, executive := range seed.ExecutivesSlice {
		err := seedStore.Executives.Create(ctx, executive)
		if err != nil {
			if errors.Is(err, apperrors.ErrExecutiveDuplicateEmail) {
				logger.Info(fmt.Sprintf("Executive with email %s already exists, skipping...", executive.Email))
				continue
			}
			if errors.Is(err, apperrors.ErrExecutiveDuplicateUsername) {
				logger.Info(fmt.Sprintf("Executive with username %s already exists, skipping...", executive.Username))
				continue
			}
			logger.Error("Error creating executive", "error", err)
			continue
		}
		numberOfExecutives++
	}

	logger.Info(fmt.Sprintf("Successfully seeded %d executives", numberOfExecutives))
}

func seedTeachers(ctx context.Context, db *sql.DB, logger *slog.Logger) {

	seedStore := sqlconnect.NewStorage(db, logger)

	numberOfTeachers := 0

	for _, teacher := range seed.TeachersSlice {
		err := seedStore.Teachers.Create(ctx, teacher)
		if err != nil {
			if errors.Is(err, apperrors.ErrTeacherDuplicateEmail) {
				logger.Info(fmt.Sprintf("Teacher with email %s already exists, skipping...", teacher.Email))
				continue
			}
			if errors.Is(err, apperrors.ErrTeacherDuplicateFirstName) {
				logger.Info(fmt.Sprintf("Teacher with first name %s already exists, skipping...", teacher.FirstName))
				continue
			}
			if errors.Is(err, apperrors.ErrTeacherDuplicateLastName) {
				logger.Info(fmt.Sprintf("Teacher with last name %s already exists, skipping...", teacher.LastName))
				continue
			}
			logger.Error("Error creating teacher", "error", err)
		}
		numberOfTeachers++
	}

	logger.Info(fmt.Sprintf("Successfully seeded %d teachers", numberOfTeachers))
}
