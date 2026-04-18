package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

type errorResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// Write sends the error response as JSON. Set e.Status and e.Message before calling.
func (e *errorResponse) Write(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(e.Status)
	if err := json.NewEncoder(w).Encode(e); err != nil {
		log.Println("Error encoding error response:", err)
	}
}

func (e *errorResponse) ErrorInternalServer(w http.ResponseWriter)   { e.Write(w) }
func (e *errorResponse) ErrorNotFound(w http.ResponseWriter)         { e.Write(w) }
func (e *errorResponse) ErrorBadRequest(w http.ResponseWriter)       { e.Write(w) }
func (e *errorResponse) ErrorMethodNotAllowed(w http.ResponseWriter) { e.Write(w) }
func (e *errorResponse) ErrorUnauthorized(w http.ResponseWriter)     { e.Write(w) }
