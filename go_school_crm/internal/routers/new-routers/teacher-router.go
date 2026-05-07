package newrouters

import (
	"net/http"

	"github.com/Milua25/go_school_crm/internal/handlers"
)

func teacherRouter(deps handlers.Dependencies) *http.ServeMux {
	mux := http.NewServeMux()

	// create a new teacher handler
	teacherHandler := handlers.TeacherHandler{Dependencies: deps}
	mux.HandleFunc("GET /teachers/", teacherHandler.GetAllTeachersHandler)
	mux.HandleFunc("GET /teachers/{id}", teacherHandler.GetTeacherByIdHandler)
	mux.HandleFunc("POST /create-teachers/", teacherHandler.AddTeacherHandler)
	mux.HandleFunc("PUT /update-teachers/{id}", teacherHandler.UpdateTeacherHandler)
	mux.HandleFunc("DELETE /delete-teachers/{id}", teacherHandler.DeleteTeacherHandler)
	mux.HandleFunc("PATCH /patch-teachers/{id}", teacherHandler.PatchTeacherHandler)
	mux.HandleFunc("PATCH /patch-teachers/", teacherHandler.PatchTeacherHandler)
	mux.HandleFunc("DELETE /delete-teachers/", teacherHandler.DeleteMultipleTeachersHandler)
	mux.HandleFunc("GET /teachers/{id}/students", teacherHandler.GetStudentIdByTeacherIdHandler) // TODO: implement this handler to get students of a teacher
	mux.HandleFunc("GET /teachers/{id}/studentscount", teacherHandler.GetAllTeachersHandler)     // TODO: implement this handler to get students of a teacher

	return mux
}
