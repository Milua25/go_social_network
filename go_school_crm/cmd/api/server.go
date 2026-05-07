package main

import (
	"context"
	"crypto/tls"
	"database/sql"
	"embed"
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/Milua25/go_school_crm/internal/config"
	"github.com/Milua25/go_school_crm/internal/handlers"
	"github.com/Milua25/go_school_crm/internal/middlewares"
	"github.com/Milua25/go_school_crm/internal/repository/sqlconnect"
	"github.com/Milua25/go_school_crm/pkg/utils"
	"github.com/go-playground/validator/v10"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

const serverAddr = ":3000"

//go:embed migrations/*.sql
var migrations embed.FS

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatalln("Error loading configuration:", err)
	}

	// set up the logger
	logger := buildLogger(cfg.Slogger)
	// set the logger as the default logger
	slog.SetDefault(logger)

	// set up the validator
	validate := buildValidator()

	// tls configuration
	tlsConfig := buildTlsConfig()

	// connect to the database
	mysqlDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?multiStatements=true", cfg.DBConfig.User, cfg.DBConfig.Password, cfg.DBConfig.Host, cfg.DBConfig.Port, cfg.DBConfig.DBName)
	// connect to the database
	db, err := sqlconnect.ConnectDB(mysqlDSN, cfg.DBConfig.MaxOpenConns, cfg.DBConfig.MaxIdleConns, cfg.DBConfig.MaxIdleTime, logger)
	if err != nil || db == nil {
		log.Fatalln("Error connecting to the database:", err)
	}
	defer db.Close()

	// ping the database
	err = sqlconnect.PingDB(context.Background(), db, logger)
	if err != nil {
		log.Fatalln("Error pinging the database:", err)
		os.Exit(1)
	}

	// run database migrations
	runMigrations(db)

	// initialize the application with dependencies
	deps := handlers.Dependencies{
		Store:     sqlconnect.NewStorage(db, logger),
		Validate:  validate,
		Logger:    logger,
		JWTConfig: cfg.JWTConfig,
	}

	hppOptions := middlewares.HPPOptions{
		CheckQuery:                  true,
		CheckBody:                   true,
		CheckHeaders:                true,
		CheckParams:                 true,
		CheckMethod:                 true,
		Whitelist:                   []string{"sort_by", "sort_order", "first_name", "last_name", "id", "email", "password", "age", "class", "subject"},
		Blacklist:                   []string{"password", "confirm_password"},
		CheckBodyOnlyForContentType: "application/x-www-form-urlencoded",
	}

	app := &app{
		cfg:       cfg,
		deps:      deps,
		tlsConfig: tlsConfig,

		// Order matters: security headers first, input sanitization next, rate limiting early,
		// CORS before body handling, response timing wrapper, compression last so it wraps final output.
		middlewares: []utils.Middleware{
			middlewares.SecurityHeaders, // set headers early
			middlewares.Hpp(hppOptions), // sanitize input
			middlewares.NewRateLimiter(10, 2*time.Minute, logger).RateLimiterMiddleware,
			middlewares.CORSMiddleware,
			middlewares.ResponseTimeMiddleware,
			middlewares.CompressionMiddleware,
		},
	}

	app.start()
}

func buildLogger(logConfig config.LogConfig) *slog.Logger {
	logLevel := &slog.LevelVar{}
	switch strings.ToUpper(logConfig.Level) {
	case "DEBUG":
		logLevel.Set(slog.LevelDebug)
	case "WARN":
		logLevel.Set(slog.LevelWarn)
	case "ERROR":
		logLevel.Set(slog.LevelError)
	default:
		logLevel.Set(slog.LevelInfo)
	}

	logOptions := slog.HandlerOptions{
		Level: logLevel,
	}
	log.Println("Log level:", logLevel.String())

	// Console: pretty handler; optional file: JSON handler
	consoleHandler := utils.NewPrettySlogHandler(os.Stdout, utils.PrettySlogHandlerOptions{
		SlogOptions: logOptions,
	})
	var loggerHandler slog.Handler = consoleHandler
	if logConfig.Filepath != "" {
		if err := os.MkdirAll(filepath.Dir(logConfig.Filepath), 0755); err != nil {
			log.Fatalf("create log directory: %v", err)
		}
		logFile, err := os.OpenFile(logConfig.Filepath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			log.Fatalf("open log file: %v", err)
		}
		defer logFile.Close()
		fileHandler := slog.NewJSONHandler(logFile, &logOptions)
		loggerHandler = utils.NewMultiHandler(consoleHandler, fileHandler)
	}
	logger := slog.New(loggerHandler)

	return logger
}

func buildValidator() *validator.Validate {

	validate := validator.New()
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" || name == "" {
			return fld.Name
		}
		return name
	})
	return validate
}

func buildTlsConfig() *tls.Config {
	return &tls.Config{
		MinVersion: tls.VersionTLS12,
		ClientAuth: tls.RequireAndVerifyClientCert,
		ClientCAs:  utils.LoadClientCAs(filepath.Join("certs", "cert.pem")),
	}
}

func runMigrations(db *sql.DB) {
	// run database migrations
	src, err := iofs.New(migrations, "migrations")
	if err != nil {
		log.Fatal("Failed to load migration source: ", err)
	}
	driver, err := mysql.WithInstance(db, &mysql.Config{})
	if err != nil {
		log.Fatal("Failed to create migration driver: ", err)
	}

	m, err := migrate.NewWithInstance("iofs", src, "mariadb", driver)
	if err != nil {
		log.Fatal("Failed to create migrate instance: ", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatal("Failed to run migrations: ", err)
	}
	log.Println("Database migrations applied successfully")
}
