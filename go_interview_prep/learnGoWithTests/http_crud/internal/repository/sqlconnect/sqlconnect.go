package sqlconnect

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectDB(addr string, maxOpenConns int, maxIdleConns int, maxIdleTime string, logger *slog.Logger) (*sql.DB, error) {
	db, err := sql.Open("mysql", addr)
	if err != nil {
		logger.Error("error connecting to the database", "error", err)
		return nil, err
	}
	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleConns)
	logger.Debug("database pool configured", "max_open", maxOpenConns, "max_idle", maxIdleConns)
	duration, err := time.ParseDuration(maxIdleTime)
	if err != nil {
		logger.Error("error parsing max idle time", "error", err)
		return nil, err
	}
	db.SetConnMaxIdleTime(duration)
	logger.Debug("max idle time set", "duration", duration)
	return db, nil
}

// PingDB pings the database to verify connectivity.
func PingDB(ctx context.Context, db *sql.DB, logger *slog.Logger) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	err := db.PingContext(ctx)
	if err != nil {
		logger.Error("error pinging the database", "error", err)
		return fmt.Errorf("error pinging the database: %w", err)
	}
	logger.Info("database ping successful")
	return nil
}
