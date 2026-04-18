package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Addr      string
	ENV       string
	DBConfig  DBConfig
	JWTConfig JWTConfig
	TLSConfig TLSConfig
	Slogger   LogConfig
}
type DBConfig struct {
	Host         string
	Port         string
	User         string
	Password     string
	DBName       string
	MaxOpenConns int
	MaxIdleConns int
	MaxIdleTime  string
}

type TLSConfig struct {
	CertFile     string
	KeyFile      string
	ClientCAFile string
}
type JWTConfig struct {
	SecretKey string
	ExpTime   string
}

type LogConfig struct {
	Level    string
	Filepath string
}

func loadEnv() {
	log.Println("Loading Environment variables")

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}

func Load() (Config, error) {
	loadEnv()
	var missingVars []string

	requiredVars := func(key string) string {
		value := os.Getenv(key)
		if value == "" {
			missingVars = append(missingVars, key)
		}
		return value
	}

	optionalVars := func(key, fallback string) string {
		if v := os.Getenv(key); v != "" {
			return v
		}
		return fallback
	}

	cfg := Config{
		Addr: optionalVars("SERVER_ADDR", ":3000"),
		ENV:  optionalVars("ENV", "development"),
		DBConfig: DBConfig{
			Host:         requiredVars("DB_HOST"),
			Port:         requiredVars("DB_PORT"),
			User:         requiredVars("DB_USER"),
			Password:     requiredVars("DB_PASSWORD"),
			DBName:       requiredVars("DB_NAME"),
			MaxOpenConns: 10,
			MaxIdleConns: 5,
			MaxIdleTime:  "10m",
		},
		JWTConfig: JWTConfig{
			SecretKey: requiredVars("JWT_SECRET"),
			ExpTime:   optionalVars("JWT_EXPIRATION_HOURS", "24"),
		},
		TLSConfig: TLSConfig{
			CertFile:     optionalVars("TLS_CERT_FILE", "certs/cert.pem"),
			KeyFile:      optionalVars("TLS_KEY_FILE", "certs/key.pem"),
			ClientCAFile: optionalVars("TLS_CLIENT_CA_FILE", "certs/cert.pem"),
		},
		Slogger: LogConfig{
			Level:    optionalVars("LOG_LEVEL", "INFO"),
			Filepath: optionalVars("LOG_FILE", "logs/app.log"),
		},
	}
	if len(missingVars) > 0 {
		return Config{}, fmt.Errorf("missing required environment variables: %s", strings.Join(missingVars, ", "))
	}
	return cfg, nil
}
