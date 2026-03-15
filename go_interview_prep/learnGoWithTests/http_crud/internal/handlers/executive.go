package handlers

import (
	"log/slog"
	"net/http"

	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/repository/sqlconnect"
)

type ExecutiveHandler struct {
	Store sqlconnect.Storage
}

// executives Route Handler
func (h *ExecutiveHandler) GetExecutivesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		slog.Debug("executives method not allowed", "method", r.Method)
		errorResponse := &errorResponse{
			Status:  http.StatusMethodNotAllowed,
			Message: "Method not allowed",
		}
		errorResponse.ErrorMethodNotAllowed(w)
		return
	}
	_, err := w.Write([]byte("Hello, Executives!"))
	if err != nil {
		slog.Error("executives write response failed", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
