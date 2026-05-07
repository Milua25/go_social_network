package newrouters

import (
	"net/http"

	"github.com/Milua25/go_school_crm/internal/handlers"
)

func studentRouter(deps handlers.Dependencies) *http.ServeMux {
	mux := http.NewServeMux()

	// create a student handler
	studentHandler := handlers.StudentHandler{Dependencies: deps}
	mux.HandleFunc("GET /students", studentHandler.GetStudentsHandler)
	mux.HandleFunc("GET /students/{id}", studentHandler.GetStudentByIdHandler)
	mux.HandleFunc("POST /create-students/", studentHandler.AddStudentHandler)
	mux.HandleFunc("PUT /update-students/{id}", studentHandler.UpdateStudentHandler)
	mux.HandleFunc("DELETE /delete-students/{id}", studentHandler.DeleteStudentHandler)
	mux.HandleFunc("DELETE /delete-students/", studentHandler.DeleteMultipleStudentsHandler)
	mux.HandleFunc("PATCH /patch-students/{id}", studentHandler.PatchStudentHandler)

	return mux
}
