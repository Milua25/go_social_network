package middlewares

import (
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// get the visitor's IP address from the request
func getVisitorIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[0]); ip != "" {
			return ip
		}
	}
	if xRip := strings.TrimSpace(r.Header.Get("X-Real-IP")); xRip != "" {
		return xRip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return "unknown"
	// var visitorIP string
	// for _, h := range []string{"X-Forwarded-For", "X-Real-IP"} {
	// 	for _, ip := range strings.Split(r.Header.Get(h), ",") {
	// 		ip = strings.TrimSpace(ip)
	// 		if ip != "" {
	// 			visitorIP = ip
	// 		}
	// 	}
	// }
	// return visitorIP
}

func (rl *rateLimiter) RateLimiterMiddleware(next http.Handler) http.Handler {
	rl.logger.Debug("rate limiter middleware initialized", "limit", rl.limit, "reset_time", rl.resetTime)
	type errBody struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := getVisitorIP(r)
		rl.mu.Lock()
		rl.visitors[ip]++
		count := rl.visitors[ip]
		defer rl.mu.Unlock()

		if count > rl.limit {
			rl.logger.Warn("rate limit exceeded", "ip", ip, "count", count, "limit", rl.limit, "path", r.URL.Path)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			_ = json.NewEncoder(w).Encode(errBody{
				Status:  http.StatusTooManyRequests,
				Message: "Rate limit exceeded",
			})
			return
		}

		// // get the visitor's IP address
		// visitorIP := getVisitorIP(r) // get the visitor's IP address

		// if _, exists := rl.visitors[visitorIP]; !exists {
		// 	fmt.Println("Visitor IP:", visitorIP, "not found in map, adding to map")
		// 	rl.visitors[visitorIP] = 0
		// }
		// rl.visitors[visitorIP]++
		// log.Println("Visitor IP:", visitorIP, "has made", rl.visitors[visitorIP], "requests")

		// if rl.visitors[visitorIP] > rl.limit {
		// 	http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
		// 	log.Println("Rate limit exceeded for visitor IP:", visitorIP)
		// 	return
		// }

		next.ServeHTTP(w, r)
	})
}

type rateLimiter struct {
	mu        sync.Mutex
	visitors  map[string]int  // tracks the number of requests per visitor
	limit     int             // the maximum number of requests per visitor
	resetTime time.Duration   // the time when the rate limit will be reset
	ticker    *time.Ticker    // the ticker to reset the visitor count
	logger    *slog.Logger    // logger for rate limit and reset events
}

func NewRateLimiter(limit int, resetTime time.Duration, logger *slog.Logger) *rateLimiter {
	if logger == nil {
		logger = slog.Default()
	}
	rl := &rateLimiter{
		visitors:  make(map[string]int),
		limit:     limit,
		resetTime: resetTime,
		ticker:    time.NewTicker(resetTime),
		logger:    logger,
	}
	go rl.resetVisitorCount()
	return rl
}

func (rl *rateLimiter) resetVisitorCount() {
	for range rl.ticker.C {
		rl.mu.Lock()
		rl.visitors = make(map[string]int)
		rl.mu.Unlock()
		rl.logger.Debug("rate limiter visitor count reset")
	}
}
