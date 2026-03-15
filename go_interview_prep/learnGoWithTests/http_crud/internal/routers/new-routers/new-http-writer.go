package newrouters

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/handlers"
	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/repository/sqlconnect"
	"github.com/go-playground/validator/v10"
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

func NewRouter(store sqlconnect.Storage, validate *validator.Validate, logger *slog.Logger) *http.ServeMux {
	mux := http.NewServeMux()

	// root handler
	mux.Handle("/", http.HandlerFunc(handlers.RootHandler))

	// create a new teacher handler
	teacherHandler := handlers.TeacherHandler{Store: store, Validate: validate, Logger: logger}
	mux.HandleFunc("GET /teachers/", teacherHandler.GetAllTeachersHandler)
	mux.HandleFunc("GET /teachers/{id}", teacherHandler.GetTeacherByIdHandler)
	mux.HandleFunc("POST /create-teachers/", teacherHandler.AddTeacherHandler)
	mux.HandleFunc("PUT /update-teachers/{id}", teacherHandler.UpdateTeacherHandler)
	mux.HandleFunc("DELETE /delete-teachers/{id}", teacherHandler.DeleteTeacherHandler)
	mux.HandleFunc("PATCH /patch-teachers/{id}", teacherHandler.PatchTeacherHandler)
	mux.HandleFunc("PATCH /patch-teachers/", teacherHandler.PatchTeacherHandler)
	mux.HandleFunc("DELETE /delete-teachers/", teacherHandler.DeleteMultipleTeachersHandler)

	// create a student handler
	studentHandler := handlers.StudentHandler{Store: store, Validate: validate, Logger: logger}
	mux.HandleFunc("GET /students", studentHandler.GetStudentsHandler)
	mux.HandleFunc("GET /students/{id}", studentHandler.GetStudentByIdHandler)
	mux.HandleFunc("POST /create-students/", studentHandler.AddStudentHandler)
	mux.HandleFunc("PUT /update-students/{id}", studentHandler.UpdateStudentHandler)
	mux.HandleFunc("DELETE /delete-students/{id}", studentHandler.DeleteStudentHandler)
	mux.HandleFunc("DELETE /delete-students/", studentHandler.DeleteMultipleStudentsHandler)
	mux.HandleFunc("PATCH /patch-students/{id}", studentHandler.PatchStudentHandler)

	// create an executive handler
	executiveHandler := handlers.ExecutiveHandler{Store: store}
	mux.HandleFunc("GET /execs", executiveHandler.GetExecutivesHandler)

	return mux
}
