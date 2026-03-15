package main

import (
	"context"
	"crypto/tls"
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/middlewares"
	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/repository/sqlconnect"
	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/pkg/utils"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
)

const serverAddr = ":3000"

func loadEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}

func main() {
	// load the environment variables
	loadEnv()

	var (
		dbHost      = os.Getenv("DB_HOST")
		dbPort      = os.Getenv("DB_PORT")
		dbUser      = os.Getenv("DB_USER")
		dbPassword  = os.Getenv("DB_PASSWORD")
		dbName      = os.Getenv("DB_NAME")
		logLevelStr = os.Getenv("LOG_LEVEL")
		logFilePath = os.Getenv("LOG_FILE")
	)

	// create a logger
	logLevel := &slog.LevelVar{}

	// switch case for the log level
	switch strings.ToUpper(logLevelStr) {
	case "DEBUG":
		logLevel.Set(slog.LevelDebug)
	case "INFO":
		logLevel.Set(slog.LevelInfo)
	case "WARN":
		logLevel.Set(slog.LevelWarn)
	case "ERROR":
		logLevel.Set(slog.LevelError)
	default:
		logLevel.Set(slog.LevelInfo)
	}

	validate := validator.New()

	logOptions := slog.HandlerOptions{
		Level: logLevel,
	}
	log.Println("Log level:", logLevel.String())

	// Console: pretty handler; optional file: JSON handler
	consoleHandler := utils.NewPrettySlogHandler(os.Stdout, utils.PrettySlogHandlerOptions{
		SlogOptions: logOptions,
	})
	var loggerHandler slog.Handler = consoleHandler
	if logFilePath != "" {
		if err := os.MkdirAll(filepath.Dir(logFilePath), 0755); err != nil {
			log.Fatalf("create log directory: %v", err)
		}
		logFile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			log.Fatalf("open log file: %v", err)
		}
		defer logFile.Close()
		fileHandler := slog.NewJSONHandler(logFile, &logOptions)
		loggerHandler = utils.NewMultiHandler(consoleHandler, fileHandler)
	}
	logger := slog.New(loggerHandler)

	// set the logger as the default logger
	slog.SetDefault(logger)

	//add tls
	certFile := filepath.Join("certs", "cert.pem")
	keyFile := filepath.Join("certs", "key.pem")

	tlsConfig := &tls.Config{
		MinVersion: tls.VersionTLS12,
		ClientAuth: tls.RequireAndVerifyClientCert,
		ClientCAs:  utils.LoadClientCAs(filepath.Join("certs", "cert.pem")),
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

	mysqlDSN := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s", dbUser, dbPassword, dbHost, dbPort, dbName)

	cfg := config{
		addr: serverAddr,
		env:  os.Getenv("ENV"),
		db: dbConfig{
			addr: mysqlDSN,
			// port:         dbPort,
			maxOpenConns: 10,
			maxIdleConns: 5,
			maxIdleTime:  "10m",
		},
		logger: logger,
	}

	// connect to the database
	db, err := sqlconnect.ConnectDB(cfg.db.addr, cfg.db.maxOpenConns, cfg.db.maxIdleConns, cfg.db.maxIdleTime, cfg.logger)
	if err != nil || db == nil {
		log.Fatalln("Error connecting to the database:", err)
	}
	defer db.Close()

	// ping the database
	err = sqlconnect.PingDB(context.Background(), db, cfg.logger)
	if err != nil {
		log.Fatalln("Error pinging the database:", err)
		os.Exit(1)
	}

	app := &app{
		config:    cfg,
		store:     sqlconnect.NewStorage(db, logger),
		tlsConfig: tlsConfig,
		validate:  validate,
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
		certConfig: certConfig{
			certFile: certFile,
			keyFile:  keyFile,
		},
	}

	app.start()
}
