package middlewares

import (
	"log/slog"
	"net/http"
	"time"
)

// response writer wrapper
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	written    bool
	start      time.Time
}

// override the WriteHeader method to store the status code
func (rw *responseWriter) WriteHeader(statusCode int) {
	if rw.written {
		slog.Debug("response write_header already called")
		return
	}
	rw.statusCode = statusCode
	rw.written = true
	rw.ResponseWriter.Header().Set("X-Response-Time", time.Since(rw.start).String())
	rw.ResponseWriter.WriteHeader(statusCode)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.written {
		rw.WriteHeader(http.StatusOK)

	}
	return rw.ResponseWriter.Write(b)
}

func (rw *responseWriter) Flush() {
	if f, ok := rw.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func ResponseTimeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(rw, r)
		slog.Debug("request completed", "method", r.Method, "path", r.URL.Path, "status", rw.statusCode, "duration", time.Since(start))
	})
}
