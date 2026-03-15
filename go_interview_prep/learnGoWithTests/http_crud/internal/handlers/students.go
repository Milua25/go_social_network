package handlers

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/models"
	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/repository/sqlconnect"
	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/pkg/utils"
	"github.com/go-playground/validator/v10"
)

// StudentHandler struct
type StudentHandler struct {
	Store    sqlconnect.Storage
	Validate *validator.Validate
	Logger   *slog.Logger
}

// var (
// 	nextIdStudent int        = 1
// 	students                 = make(map[int]*models.Student, len(seed.StudentsSlice))
// 	studentsMutex sync.Mutex = sync.Mutex{}
// )

// func init() {
// 	// initialize the students map
// 	for index, student := range seed.StudentsSlice {
// 		students[index+nextIdStudent] = student
// 		nextIdStudent++
// 	}
// }

// GetStudentsHandler Route
func (h *StudentHandler) GetStudentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		errorResponse := &errorResponse{
			Status:  http.StatusMethodNotAllowed,
			Message: "Method not allowed",
		}
		errorResponse.ErrorMethodNotAllowed(w)
		return
	}

	// path := r.URL.Path
	// trimPath := strings.TrimPrefix(path, "/students/")
	// id := strings.TrimSuffix(trimPath, "/")
	ctx := r.Context()

	// get query params from the request url ?query=param&query=param
	queryParams := r.URL.Query()

	sortBy := queryParams.Get("sort_by")
	sortOrder := queryParams.Get("sort_order")

	h.Logger.Debug("query params", "sort_by", sortBy, "sort_order", sortOrder)

	filter := &models.StudentFilter{
		FirstName: queryParams.Get("first_name"),
		LastName:  queryParams.Get("last_name"),
		Email:     queryParams.Get("email"),
		Class:     queryParams.Get("class"),
	}

	limit, err := strconv.Atoi(queryParams.Get("limit"))
	if err != nil {
		limit = 0
	}
	offset, err := strconv.Atoi(queryParams.Get("offset"))
	if err != nil {
		offset = 0
	}

	sortParams := &models.StudentSortParams{
		SortBy: []string{sortBy},
		Limit:  limit,
		Offset: offset,
	}

	studentsList, err := h.Store.Students.GetAll(ctx, filter, sortParams)
	if err != nil {
		h.Logger.Error("get students failed", "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusInternalServerError,
			Message: "Error getting the students",
		}
		errorResponse.ErrorInternalServer(w)
		return
	}
	response := &customResponse{
		Status:  http.StatusOK,
		Message: "All students found",
		Data:    studentsList,
	}
	response.WriteJSONResponse(w)
}

// GetStudentByIdHandler Route
func (h *StudentHandler) GetStudentByIdHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := r.URL.Path
	trimPath := strings.TrimPrefix(path, "/students/")
	idStr := strings.TrimSuffix(trimPath, "/")
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Debug("get student by id invalid id", "id", idStr, "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Invalid ID",
		}
		errorResponse.ErrorBadRequest(w)
		return
	}
	ctx := r.Context()
	student, err := h.Store.Students.GetById(ctx, idInt)
	if err != nil {
		if errors.Is(err, sqlconnect.ErrStudentNotFound) {
			errorResponse := &errorResponse{
				Status:  http.StatusNotFound,
				Message: "Student not found",
			}
			errorResponse.ErrorNotFound(w)
			return
		}
		h.Logger.Error("get student by id failed", "id", idInt, "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusInternalServerError,
			Message: "Error getting the student",
		}
		errorResponse.ErrorInternalServer(w)
		return
	}
	response := &customResponse{
		Status:  http.StatusOK,
		Message: "Student found",
		Data:    student,
	}
	response.WriteJSONResponse(w)
}

// AddStudentHandler Route
func (h *StudentHandler) AddStudentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		errorResponse := &errorResponse{
			Status:  http.StatusMethodNotAllowed,
			Message: "Method not allowed",
		}
		errorResponse.ErrorMethodNotAllowed(w)
		return
	}
	ctx := r.Context()

	var studentsList []*models.Student
	defer r.Body.Close()
	// mutex lock
	// studentsMutex.Lock()
	// defer studentsMutex.Unlock()

	// student.ID = nextIdStudent
	// student.CreatedAt = time.Now()
	// student.UpdatedAt = time.Now()

	// parse the form data (application/x-www-form-urlencoded)
	if r.Header.Get("Content-Type") == "application/x-www-form-urlencoded" {
		err := r.ParseForm()
		if err != nil {
			h.Logger.Warn("add student parse form failed", "error", err)
			errorResponse := &errorResponse{
				Status:  http.StatusBadRequest,
				Message: "there was an error parsing the form",
			}
			errorResponse.ErrorBadRequest(w)
			return
		}
		// get the form values for first_name
		firstNames := r.Form["first_name"]
		h.Logger.Debug("form first_name", "count", len(firstNames), "values", firstNames)

		if len(firstNames) > 0 {
			for index := range firstNames {
				age, err := strconv.Atoi(utils.GetFormValueAt(r.Form, index, "age"))
				if err != nil {
					errorResponse := &errorResponse{
						Status:  http.StatusBadRequest,
						Message: "Error converting age from string to integer",
					}
					errorResponse.ErrorBadRequest(w)
					return
				}
				studentsList = append(studentsList, &models.Student{
					FirstName: utils.GetFormValueAt(r.Form, index, "first_name"),
					LastName:  utils.GetFormValueAt(r.Form, index, "last_name"),
					Email:     utils.GetFormValueAt(r.Form, index, "email"),
					Password:  utils.GetFormValueAt(r.Form, index, "password"),
					Age:       age,
					Class:     utils.GetFormValueAt(r.Form, index, "class"),
				})
			}
		}

	} else if r.Header.Get("Content-Type") == "application/json" {

		// parse the json data (application/json)
		err := json.NewDecoder(r.Body).Decode(&studentsList)
		if err != nil {
			h.Logger.Warn("add student decode json failed", "error", err)
			errorResponse := &errorResponse{
				Status:  http.StatusBadRequest,
				Message: "there was an error parsing the json",
			}
			errorResponse.ErrorBadRequest(w)
			return
		}
		defer r.Body.Close()
	}
	// add the student to the students map
	// students[nextIdStudent] = &student
	// nextIdStudent++
	for _, student := range studentsList {
		h.Logger.Debug("validating student request body")
		err := h.Validate.Struct(student)
		if err != nil {
			h.Logger.Error("invalid student request body", "error", err)
			errorResponse := &errorResponse{
				Status:  http.StatusBadRequest,
				Message: "Invalid request body",
			}
			errorResponse.ErrorBadRequest(w)
			return
		}
		h.Logger.Debug("student validated")
		h.Logger.Info("creating student", "email", student.Email)
		err = h.Store.Students.Create(ctx, student)
		if err != nil {
			if errors.Is(err, sqlconnect.ErrStudentDuplicateEmail) || errors.Is(err, sqlconnect.ErrStudentDuplicateFirstName) || errors.Is(err, sqlconnect.ErrStudentDuplicateLastName) {
				errorResponse := &errorResponse{
					Status:  http.StatusConflict,
					Message: err.Error(),
				}
				errorResponse.Write(w)
				return
			}
			errorResponse := &errorResponse{
				Status:  http.StatusInternalServerError,
				Message: "error creating the student: " + err.Error(),
			}
			h.Logger.Error("create student failed", "error", err)
			errorResponse.ErrorInternalServer(w)
			return
		}
	}
	h.Logger.Info("students created", "count", len(studentsList))
	// create a response
	response := &customResponse{
		Status:  http.StatusCreated,
		Message: "Student added successfully",
		Data:    studentsList,
	}
	response.WriteJSONResponse(w)
}

// UpdateStudentHandler Route
func (h *StudentHandler) UpdateStudentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		errorResponse := &errorResponse{
			Status:  http.StatusMethodNotAllowed,
			Message: "Method not allowed",
		}
		errorResponse.ErrorMethodNotAllowed(w)
		return
	}
	ctx := r.Context()

	idStr := r.PathValue("id")
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Debug("update student invalid id", "id", idStr, "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Invalid ID",
		}
		errorResponse.ErrorBadRequest(w)
		return
	}

	var updateStudent models.Student
	err = json.NewDecoder(r.Body).Decode(&updateStudent)
	if err != nil {
		h.Logger.Warn("update student decode failed", "id", idInt, "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusInternalServerError,
			Message: "Invalid student request body",
		}
		errorResponse.ErrorInternalServer(w)
		return
	}

	// validate the request body
	err = h.Validate.Struct(updateStudent)
	if err != nil {
		h.Logger.Debug("update student validation failed", "id", idInt, "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Invalid student request body",
		}
		errorResponse.ErrorBadRequest(w)
		return
	}

	err = h.Store.Students.UpdateById(ctx, idInt, &updateStudent)
	if err != nil {
		if errors.Is(err, sqlconnect.ErrStudentNotFound) {
			errorResponse := &errorResponse{
				Status:  http.StatusNotFound,
				Message: "Student not found",
			}
			errorResponse.ErrorNotFound(w)
			return
		}
		h.Logger.Error("update student failed", "id", idInt, "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusInternalServerError,
			Message: "Error updating the student",
		}
		errorResponse.ErrorInternalServer(w)
		return
	}

	// create a response
	response := &customResponse{
		Status:  http.StatusAccepted,
		Message: "Student updated successfully",
		Data:    nil,
	}
	response.WriteJSONResponse(w)
}

// DeleteStudentHandler Route
func (h *StudentHandler) DeleteStudentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		errorResponse := &errorResponse{
			Status:  http.StatusMethodNotAllowed,
			Message: "Method not allowed",
		}
		errorResponse.ErrorMethodNotAllowed(w)
		return
	}
	ctx := r.Context()

	idStr := r.PathValue("id")
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Debug("delete student invalid id", "id", idStr, "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Invalid ID",
		}
		errorResponse.ErrorBadRequest(w)
		return
	}

	err = h.Store.Students.DeleteById(ctx, idInt)
	if err != nil {
		if errors.Is(err, sqlconnect.ErrStudentNotFound) {
			errorResponse := &errorResponse{
				Status:  http.StatusNotFound,
				Message: "Student not found",
			}
			errorResponse.ErrorNotFound(w)
			return
		}
		h.Logger.Error("delete student failed", "id", idInt, "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusInternalServerError,
			Message: "Error deleting the student",
		}
		errorResponse.ErrorInternalServer(w)
		return
	}
	h.Logger.Info("student deleted", "id", idInt)
	// create a response
	response := &customResponse{
		Status:  http.StatusNoContent,
		Message: "Student deleted successfully",
		Data:    nil,
	}
	response.WriteJSONResponse(w)
}

// DeleteMultipleStudentsHandler Route
func (h *StudentHandler) DeleteMultipleStudentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		errorResponse := &errorResponse{
			Status:  http.StatusMethodNotAllowed,
			Message: "Method not allowed",
		}
		errorResponse.ErrorMethodNotAllowed(w)
		return
	}
	ctx := r.Context()
	defer r.Body.Close()

	var deleteStudents []int
	err := json.NewDecoder(r.Body).Decode(&deleteStudents)
	if err != nil {
		h.Logger.Warn("delete students decode failed", "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusInternalServerError,
			Message: "Error parsing the request body",
		}
		errorResponse.ErrorInternalServer(w)
		return
	}
	err = h.Store.Students.DeleteByIds(ctx, deleteStudents)
	if err != nil {
		if errors.Is(err, sqlconnect.ErrStudentNotFound) {
			errorResponse := &errorResponse{
				Status:  http.StatusNotFound,
				Message: err.Error(),
			}
			errorResponse.ErrorNotFound(w)
			return
		}
		h.Logger.Error("delete students failed", "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}
		errorResponse.ErrorInternalServer(w)
		return
	}
	h.Logger.Info("students deleted", "count", len(deleteStudents))

	// create a response
	response := &customResponse{
		Status:  http.StatusNoContent,
		Message: "Students deleted successfully",
		Data:    nil,
	}
	response.WriteJSONResponse(w)
}

// PatchStudentHandler Route
func (h *StudentHandler) PatchStudentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		errorResponse := &errorResponse{
			Status:  http.StatusMethodNotAllowed,
			Message: "Method not allowed",
		}
		errorResponse.ErrorMethodNotAllowed(w)
		return
	}
	ctx := r.Context()

	idStr := r.PathValue("id")
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Debug("patch student invalid id", "id", idStr, "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Invalid ID",
		}
		errorResponse.ErrorBadRequest(w)
		return
	}
	var patchStudent map[string]interface{}
	err = json.NewDecoder(r.Body).Decode(&patchStudent)
	if err != nil {
		h.Logger.Warn("patch student decode failed", "id", idInt, "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Invalid request body",
		}
		errorResponse.ErrorBadRequest(w)
		return
	}
	if len(patchStudent) == 0 {
		h.Logger.Debug("patch student empty body", "id", idInt)
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Request body must contain at least one field to update",
		}
		errorResponse.ErrorBadRequest(w)
		return
	}

	err = h.Store.Students.PatchById(ctx, idInt, patchStudent)
	if err != nil {
		if errors.Is(err, sqlconnect.ErrStudentNotFound) {
			errorResponse := &errorResponse{
				Status:  http.StatusNotFound,
				Message: err.Error(),
			}
			errorResponse.ErrorNotFound(w)
			return
		}
		h.Logger.Error("patch student failed", "id", idInt, "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}
		errorResponse.ErrorInternalServer(w)
		return
	}
	h.Logger.Info("student patched successfully", "id", idInt)
	// create a response
	response := &customResponse{
		Status:  http.StatusAccepted,
		Message: "Student patched successfully",
		Data:    nil,
	}
	response.WriteJSONResponse(w)
}
