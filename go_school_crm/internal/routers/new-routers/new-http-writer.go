package newrouters

import (
	"fmt"
	"net/http"

	"github.com/Milua25/go_school_crm/internal/handlers"
)

func testMuxHandler() *http.ServeMux {
	newMux := http.NewServeMux()

	// new http writer
	newMux.HandleFunc("POST /items/create", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello, World!")
	})

	newMux.HandleFunc("GET /items/list/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Path[len("/items/list/"):]
		fmt.Fprintf(w, "Item %s found successfully", id)
	})

	newMux.HandleFunc("PUT /items/update/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Path[len("/items/update/"):]
		fmt.Fprintf(w, "Item %s updated successfully", id)
	})

	newMux.HandleFunc("DELETE /items/delete/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Path[len("/items/delete/"):]
		fmt.Fprintf(w, "Item %s deleted successfully", id)
	})

	newMux.HandleFunc("GET /items/list/{path...}", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path[len("/items/list/"):]
		fmt.Fprintf(w, "Path %s found successfully", path)
	})

	return newMux
}

func MainRouter(deps handlers.Dependencies) *http.ServeMux {
	// mux := http.NewServeMux()

	// root handler
	// mux.Handle("/", http.HandlerFunc(handlers.RootHandler))

	tRouter := teacherRouter(deps)
	sRouter := studentRouter(deps)
	eRouter := executiveRouter(deps)

	eRouter.Handle("/", sRouter)

	tRouter.Handle("/", eRouter)

	return tRouter
}
