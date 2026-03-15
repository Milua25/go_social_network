package sqlconnect

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"context"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectDB(addr string, maxOpenConns int, maxIdleConns int, maxIdleTime string) (*sql.DB, error) {
	db, err := sql.Open("mysql", addr)
	if err != nil {
		log.Println("Error connecting to the database:", err)
		return nil, err
	}
	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdleConns)
	log.Println("Max open connections:", maxOpenConns)
	log.Println("Max idle connections:", maxIdleConns)
	duration, err := time.ParseDuration(maxIdleTime)
	if err != nil {
		log.Println("Error parsing max idle time:", err)
		return nil, err
	}
	db.SetConnMaxIdleTime(duration)
	log.Println("Max idle time:", duration)
	return db, nil
}

// ping the database
func PingDB(ctx context.Context, db *sql.DB) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	err := db.PingContext(ctx)
	if err != nil {
		log.Println("Error pinging the database:", err)
		return fmt.Errorf("error pinging the database: %w", err)
	}
	return nil
}
