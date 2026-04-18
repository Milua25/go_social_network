package sqlconnect

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/Milua25/go_school_crm/internal/apperrors"
	"github.com/Milua25/go_school_crm/internal/models"
)


type executiveStorage struct {
	db     *sql.DB
	logger *slog.Logger
}

func (e *executiveStorage) Create(ctx context.Context, executive *models.Executive) error {
	e.logger.Debug("creating executive", "email", executive.Email)

	query := `
		INSERT INTO executives (first_name, last_name, email, username, password, role, inactive_status, age)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?) RETURNING id, created_at, updated_at
	`

	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	return WithTx(ctx, e.db, e.logger, func(tx *sql.Tx) error {
		var created_at, updated_at []byte
		err := tx.QueryRowContext(ctx, query,
			executive.FirstName,
			executive.LastName,
			executive.Email,
			executive.Username,
			executive.Password,
			executive.Role,
			executive.InactiveStatus,
			executive.Age,
		).Scan(&executive.ID, &created_at, &updated_at)
		if err != nil && err != sql.ErrNoRows {
			if strings.Contains(err.Error(), "Duplicate entry") {
				if strings.Contains(err.Error(), "email") {
					return apperrors.ErrExecutiveDuplicateEmail
				}
				if strings.Contains(err.Error(), "username") {
					return apperrors.ErrExecutiveDuplicateUsername
				}
			}
			return fmt.Errorf("error creating executive: %w", err)
		}
		if len(created_at) > 0 {
			executive.CreatedAt, err = time.Parse("2006-01-02 15:04:05", string(created_at))
			if err != nil {
				return fmt.Errorf("error parsing created_at: %w", err)
			}
		}
		if len(updated_at) > 0 {
			executive.UpdatedAt, err = time.Parse("2006-01-02 15:04:05", string(updated_at))
			if err != nil {
				return fmt.Errorf("error parsing updated_at: %w", err)
			}
		}
		return nil
	})
}

func (e *executiveStorage) GetAll(ctx context.Context) ([]*models.Executive, error) {
	e.logger.Info("Fetching all executives from the database")

	// prepare the SQL query
	query := `
		SELECT 
			id AS id, 
			first_name AS first_name, 
			last_name AS last_name, 
			email AS email, 
			created_at AS created_at, 
			updated_at AS updated_at, 
			inactive_status AS inactive_status 
		FROM executives`

	// set context with timeout for the query execution
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	// create a slice to hold the results
	executives := make([]*models.Executive, 0)

	// execute the query
	err := WithTx(ctx, e.db, e.logger, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, query)
		if err != nil {
			e.logger.Error("Failed to execute query", "error", err)
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var created_at, updated_at []byte
			executive := &models.Executive{}
			err := rows.Scan(
				&executive.ID,
				&executive.FirstName,
				&executive.LastName,
				&executive.Email,
				&created_at,
				&updated_at,
				&executive.InactiveStatus,
			)
			if len(created_at) > 0 {
				executive.CreatedAt, err = time.Parse("2006-01-02 15:04:05", string(created_at))
				if err != nil {
					return fmt.Errorf("error parsing created_at: %w", err)
				}
			}
			if len(updated_at) > 0 {
				executive.UpdatedAt, err = time.Parse("2006-01-02 15:04:05", string(updated_at))
				if err != nil {
					return fmt.Errorf("error parsing updated_at: %w", err)
				}
			}
			if err != nil {
				e.logger.Error("Failed to scan row", "error", err)
				return err
			}
			executives = append(executives, executive)
		}

		if err = rows.Err(); err != nil {
			e.logger.Error("Row iteration error", "error", err)
			return err
		}

		return nil

	})

	return executives, err
}

func (e *executiveStorage) GetByUsername(ctx context.Context, username string) (*models.Executive, error) {
	e.logger.Info("Fetching executive by username", "username", username)

	// prepare the SQL query
	query := `
		SELECT 
			id AS id, 
			first_name AS first_name, 
			last_name AS last_name, 
			email AS email, 
			created_at AS created_at, 
			updated_at AS updated_at, 
			inactive_status AS inactive_status,
			role AS role,
			password AS password
		FROM executives WHERE username = ?`

	// set context with timeout for the query execution
	ctx, cancel := context.WithTimeout(ctx, QueryDurationTime)
	defer cancel()

	executive := &models.Executive{}

	// execute the query
	err := WithTx(ctx, e.db, e.logger, func(tx *sql.Tx) error {
		result := tx.QueryRowContext(ctx, query, username)
		var created_at, updated_at []byte

		if err := result.Scan(
			&executive.ID,
			&executive.FirstName,
			&executive.LastName,
			&executive.Email,
			&created_at,
			&updated_at,
			&executive.InactiveStatus,
			&executive.Role,
			&executive.Password,
		); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.ErrExecutiveNotFound
			}
			e.logger.Error("Failed to scan row", "error", err)
			return err
		}
		var err error

		if len(created_at) > 0 {
			if executive.CreatedAt, err = time.Parse("2006-01-02 15:04:05", string(created_at)); err != nil {
				return fmt.Errorf("error parsing created_at: %w", err)
			}
		}
		if len(updated_at) > 0 {
			if executive.UpdatedAt, err = time.Parse("2006-01-02 15:04:05", string(updated_at)); err != nil {
				return fmt.Errorf("error parsing updated_at: %w", err)
			}
		}

		return nil
	})

	return executive, err
}

func (e *executiveStorage) GetByID(ctx context.Context, id int) (*models.Executive, error) {
	return nil, nil
}

func (e *executiveStorage) Update(ctx context.Context, executive *models.Executive) error {
	return nil
}

func (e *executiveStorage) Delete(ctx context.Context, id int) error {
	return nil
}
