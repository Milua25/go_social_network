package utils

import (
	"crypto/rand"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/argon2"
)

func LoadClientCAs(filepath string) *x509.CertPool {
	clientCAs := x509.NewCertPool()
	caCert, err := os.ReadFile(filepath)
	if err != nil {
		log.Fatalf("Failed to read %s: %v", filepath, err)
	}
	clientCAs.AppendCertsFromPEM(caCert)

	return clientCAs
}

// middleware type
type Middleware func(http.Handler) http.Handler

// apply middlewares to the handler
func ApplyMiddlewares(handler http.Handler, middlewares ...Middleware) http.Handler {
	// reverse loop so the first middleware in the slice executes first
	for i := len(middlewares) - 1; i >= 0; i-- {
		handler = middlewares[i](handler)
	}
	return handler
}

func ConvertToTime(created_at, updated_at []byte) (time.Time, time.Time, error) {
	var created_at_time, updated_at_time time.Time
	var err error
	if len(created_at) > 0 {
		created_at_time, err = time.Parse("2006-01-02 15:04:05", string(created_at))
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("error parsing created_at: %w", err)
		}
	}
	if len(updated_at) > 0 {
		updated_at_time, err = time.Parse("2006-01-02 15:04:05", string(updated_at))
		if err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("error parsing updated_at: %w", err)
		}
	}
	return created_at_time, updated_at_time, nil
}

func GenerateHashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	_, err := rand.Read(salt)
	if err != nil {
		log.Println("Failed to generate salt", "error", err)
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}
	hash := argon2.IDKey([]byte(password), salt, 1, 64*1024, 4, 32)
	saltBase64 := base64.StdEncoding.EncodeToString(salt)
	hashBase64 := base64.StdEncoding.EncodeToString(hash)
	return hashBase64 + "." + saltBase64, nil
}

func CompareHashPassword(hashedPassword, password string) bool {
	log.Printf("Comparing password: %s with hash: %s", password, hashedPassword)
	parts := strings.Split(hashedPassword, ".")
	if len(parts) != 2 {
		log.Println("Invalid hashed password format")
		return false
	}
	hashBase64 := parts[0]
	saltBase64 := parts[1]
	// decode the salt from base64
	salt, err := base64.StdEncoding.DecodeString(saltBase64)
	if err != nil {
		log.Println("Failed to decode salt", "error", err)
		return false
	}
	// decode the hash from base64
	hash, err := base64.StdEncoding.DecodeString(hashBase64)
	if err != nil {
		log.Println("Failed to decode hash", "error", err)
		return false
	}
	// generate a hash of the provided password using the same salt and parameters
	computedHash := argon2.IDKey([]byte(password), salt, 1, 64*1024, 4, 32)
	// compare the computed hash with the stored hash

	// check if the lengths of the hashes are the same to prevent timing attacks
	if len(computedHash) != len(hash) {
		return false
	}

	// use constant time comparison to prevent timing attacks
	if subtle.ConstantTimeCompare(computedHash, hash) == 1 {
		// do nothing, the hashes match
	} else {
		return false
	}

	return string(computedHash) == string(hash)
}

func GenerateJWT(userid, username, user_role, jwt_secret, jwt_expiration_hours string) (string, error) {
	// Implementation for signing token
	mapClaims := jwt.MapClaims{
		"uid":  userid,
		"user": username,
		"role": user_role,
	}

	if jwt_expiration_hours != "" {
		expHours, err := time.ParseDuration(jwt_expiration_hours + "h")
		if err != nil {
			return "", fmt.Errorf("invalid JWT expiration hours: %w", err)
		}
		mapClaims["exp"] = jwt.NewNumericDate(time.Now().Add(expHours))
	} else {
		mapClaims["exp"] = jwt.NewNumericDate(time.Now().Add(15 * time.Minute))
	}

	// Create a new token object, specifying signing method and the claims
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, mapClaims)

	// Sign and get the complete encoded token as a string using the secret
	signedToken, err := token.SignedString(jwt_secret)
	if err != nil {
		return "", fmt.Errorf("error signing token ")
	}

	return signedToken, nil
}
