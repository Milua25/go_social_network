package middlewares

import (
	"log/slog"
	"net/http"
	"slices"
)

var allowedOrigins = []string{"https://localhost:3000", "https://mywebsite.com"}
var serverAddr = "localhost:3000"

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			slog.Debug("CORS origin", "origin", origin, "path", r.URL.Path)
		}

		if !isAllowedOrigin(origin, allowedOrigins) {
			if origin != "" {
				slog.Warn("CORS origin not allowed", "origin", origin, "path", r.URL.Path)
			}
			http.Error(w, "Origin not allowed", http.StatusForbidden)
			return
		}
		if origin != "" {
			slog.Debug("CORS origin allowed", "origin", origin, "path", r.URL.Path)
		}

		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Expose-Headers", "Authorization")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Max-Age", "3600")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})

}

func isAllowedOrigin(origin string, allowedOrigins []string) bool {
	return slices.Contains(allowedOrigins, origin)
}
