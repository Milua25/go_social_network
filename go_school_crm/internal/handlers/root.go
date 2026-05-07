package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
)

func RootHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		slog.Debug("root method not allowed", "method", r.Method)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_, err := fmt.Fprintf(w, "Hello, Root!")
	if err != nil {
		slog.Error("root write response failed", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
