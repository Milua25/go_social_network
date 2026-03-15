package handlers

import (
	"fmt"
	"log"
	"net/http"
)

func RootHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_, err := fmt.Fprintf(w, "Hello, Root!")
	if err != nil {
		log.Fatalln(err)
	}
}
