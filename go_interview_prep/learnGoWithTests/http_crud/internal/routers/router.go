package routers

import (
	"net/http"

	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/handlers"
	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/repository/sqlconnect"
	"github.com/go-playground/validator/v10"
)

func MountHandlers(store sqlconnect.Storage, validator *validator.Validate) *http.ServeMux {

	// mount the handlers to the server
	mux := http.NewServeMux()

	// create a new teacher handler
	teacherHandler := handlers.TeacherHandler{Store: store, Validate: validator}
	mux.HandleFunc("/teachers/", teacherHandler.GetAllTeachersHandler)

	// normalize the path before routing the request
	// mux.HandleFunc("/teachers", func(w http.ResponseWriter, r *http.Request) {
	// 	if r.URL.Path == "/teachers" && r.URL.Path != "/teachers/" {
	// 		target := "/teachers/"
	// 		if r.URL.RawQuery != "" {
	// 			target += "?" + r.URL.RawQuery
	// 		}
	// 		log.Println("Redirecting to:", target)
	// 		http.Redirect(w, r, target, http.StatusTemporaryRedirect)
	// 		return
	// 	}
	// 	teacherHandler.GetAllTeachersHandler(w, r)
	// })

	mux.Handle("/teachers", http.RedirectHandler("/teachers/", http.StatusTemporaryRedirect))

	// normalize the path before routing the request (option 2)
	createTeacherHandler := http.HandlerFunc(teacherHandler.AddTeacherHandler)
	mux.Handle("/create-teacher", createTeacherHandler)
	mux.Handle("/create-teacher/", createTeacherHandler)

	updateTeacherHandler := http.HandlerFunc(teacherHandler.UpdateTeacherHandler)
	mux.Handle("/update-teacher", updateTeacherHandler)
	mux.Handle("/update-teacher/", updateTeacherHandler)

	patchTeacherHandler := http.HandlerFunc(teacherHandler.PatchTeacherHandler)
	mux.Handle("/patch-teacher", patchTeacherHandler)
	mux.Handle("/patch-teacher/", patchTeacherHandler)

	// create a new student handler
	studentHandler := handlers.StudentHandler{Store: store}
	mux.HandleFunc("/students/", studentHandler.GetStudentsHandler)

	deleteTeacherHandler := http.HandlerFunc(teacherHandler.DeleteTeacherHandler)
	mux.Handle("/delete-teacher", deleteTeacherHandler)
	mux.Handle("/delete-teacher/", deleteTeacherHandler)

	// create a new executive handler
	executiveHandler := handlers.ExecutiveHandler{Store: store}

	// normalize the path before routing the request for create-students (option 2)
	createStudentHandler := http.HandlerFunc(studentHandler.AddStudentHandler)
	mux.Handle("/create-student", createStudentHandler)
	mux.Handle("/create-student/", createStudentHandler)

	// root Handler
	mux.HandleFunc("/", handlers.RootHandler)
	mux.HandleFunc("/executives/", executiveHandler.GetExecutivesHandler)
	// mux.HandleFunc("/create-student/", handlers.AddStudentHandler)
	// mux.HandleFunc("/create-teacher/", handlers.AddTeacherHandler)
	return mux
}
