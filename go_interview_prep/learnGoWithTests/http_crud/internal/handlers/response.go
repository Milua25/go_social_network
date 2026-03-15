package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

type customResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func (c *customResponse) WriteJSONResponse(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(c.Status)
	if c.Status == http.StatusNoContent || c.Status == http.StatusNotModified {
		return
	}
	err := json.NewEncoder(w).Encode(c)
	if err != nil {
		log.Println("Error encoding custom response:", err)
		return
	}
}
