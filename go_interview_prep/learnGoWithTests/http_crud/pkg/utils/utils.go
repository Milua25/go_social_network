package utils

import (
	"crypto/x509"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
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
