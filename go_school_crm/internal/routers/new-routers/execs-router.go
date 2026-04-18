package newrouters

import (
	"net/http"

	"github.com/Milua25/go_school_crm/internal/handlers"
)

func executiveRouter(deps handlers.Dependencies) *http.ServeMux {
	mux := http.NewServeMux()

	// create a executive handler
	executiveHandler := handlers.ExecutiveHandler{Dependencies: deps}
	mux.HandleFunc("GET /execs", executiveHandler.GetExecutivesHandler)
	mux.HandleFunc("POST /execs/", executiveHandler.AddExecutivesHandler)
	mux.HandleFunc("PATCH /execs", executiveHandler.PatchExecutivesHandler)

	mux.HandleFunc("GET /execs/{id}", executiveHandler.GetOneExecutivesHandler)
	mux.HandleFunc("PATCH /execs/{id}", executiveHandler.PatchOneExecutivesHandler)
	mux.HandleFunc("DELETE /execs/{id}", executiveHandler.DeleteOneExecutivesHandler)
	mux.HandleFunc("POST /execs/{id}/updatepassword/", executiveHandler.UpdateOnePasswordHandler)

	// Auth
	mux.HandleFunc("POST /execs/login", executiveHandler.LoginHandler)
	mux.HandleFunc("POST /execs/logout", executiveHandler.GetExecutivesHandler)
	mux.HandleFunc("POST /execs/forgotpassword", executiveHandler.GetExecutivesHandler)
	mux.HandleFunc("POST /execs/resetpassword/reset/{token}", executiveHandler.GetExecutivesHandler)
	return mux
}
