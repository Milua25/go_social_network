package handlers

import (
	"log"
	"net/http"

	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/repository/sqlconnect"
)

type ExecutiveHandler struct {
	Store sqlconnect.Storage
}

// executives Route Handler
func (h *ExecutiveHandler) GetExecutivesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		errorResponse := &errorResponse{
			Status:  http.StatusMethodNotAllowed,
			Message: "Method not allowed",
		}
		errorResponse.ErrorMethodNotAllowed(w)
		return
	}
	_, err := w.Write([]byte("Hello, Executives!"))
	if err != nil {
		log.Fatalln(err)
	}
}
