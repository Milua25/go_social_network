package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/models"
	"github.com/Milua25/go_interview_prep/learnGoWithTests/http_crud/internal/repository/sqlconnect"
	"github.com/go-playground/validator/v10"
)

type TeacherHandler struct {
	Store    sqlconnect.Storage
	Validate *validator.Validate
}

// GetAllTeachersHandler Route
func (h *TeacherHandler) GetAllTeachersHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		errorResponse := &errorResponse{
			Status:  http.StatusMethodNotAllowed,
			Message: "Method not allowed",
		}
		errorResponse.ErrorMethodNotAllowed(w)
		return
	}

	log.Println("URL:", r.URL.String())
	log.Println("Query params:", r.URL.Query())

	var response *customResponse

	path := r.URL.Path
	trimPath := strings.TrimPrefix(path, "/teachers/")
	idString := strings.TrimSuffix(trimPath, "/")
	ctx := r.Context()

	if idString == "" {

		filter := &models.TeacherFilter{
			FirstName: r.URL.Query().Get("first_name"),
			LastName:  r.URL.Query().Get("last_name"),
			Subject:   r.URL.Query().Get("subject"),
			Class:     r.URL.Query().Get("class"),
			Email:     r.URL.Query().Get("email"),
		}

		log.Println("Filter:", filter)

		limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
		if err != nil {
			limit = 0
		}
		offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
		if err != nil {
			offset = 0
		}

		sortBy := r.URL.Query().Get("sort_by")
		log.Println("Sort by:", sortBy)

		sortByString := strings.Split(sortBy, ",")

		sortParams := &models.TeacherSortParams{
			SortBy: sortByString,
			Limit:  limit,
			Offset: offset,
		}

		teachersList, err := h.Store.Teachers.GetAll(ctx, filter, sortParams)
		if err != nil {
			errorResponse := &errorResponse{
				Status:  http.StatusInternalServerError,
				Message: err.Error(),
			}
			errorResponse.ErrorInternalServer(w)
			return
		}

		// teachersList := make([]*models.Teacher, 0, len(seed.TeachersSlice))

		// for _, teacher := range seed.TeachersSlice {
		// 	if (firstName == "" || teacher.FirstName == firstName) && (lastName == "" || teacher.LastName == lastName) {
		// 		teachersList = append(teachersList, teacher)
		// 	}
		// }

		response = &customResponse{
			Status:  http.StatusOK,
			Message: "All teachers found",
			Data:    teachersList,
		}
	} else {
		h.GetTeacherByIdHandler(w, r)
		return
	}

	switch r.Method {

	case http.MethodGet:
		// get all teachers
		response.WriteJSONResponse(w)

	default:
		errorResponse := &errorResponse{
			Status:  http.StatusMethodNotAllowed,
			Message: "Method not allowed",
		}
		errorResponse.ErrorMethodNotAllowed(w)
		return
	}
}

// GetTeacherByIdHandler Route
func (h *TeacherHandler) GetTeacherByIdHandler(w http.ResponseWriter, req *http.Request) {

	ctx := req.Context()

	idStr := req.PathValue("id")
	// get teacher by id
	intId, err := strconv.Atoi(idStr)
	if err != nil {
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Invalid ID",
		}
		errorResponse.ErrorBadRequest(w)
		return
	}
	log.Println("ID:", intId)

	teacher, err := h.Store.Teachers.GetById(ctx, intId)
	if err != nil {
		if errors.Is(err, sqlconnect.ErrTeacherNotFound) {
			errorResponse := &errorResponse{
				Status:  http.StatusNotFound,
				Message: "Teacher not found",
			}
			errorResponse.ErrorNotFound(w)
			return
		}
		errorResponse := &errorResponse{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}
		errorResponse.ErrorInternalServer(w)
		return
	}
	log.Println("Teacher:", teacher)
	response := &customResponse{
		Status:  http.StatusOK,
		Message: "Teacher found",
		Data:    teacher,
	}

	response.WriteJSONResponse(w)
}

// AddTeacherHandler Route
func (h *TeacherHandler) AddTeacherHandler(w http.ResponseWriter, req *http.Request) {

	// check if the method is POST
	if req.Method != http.MethodPost {
		errorResponse := &errorResponse{
			Status:  http.StatusMethodNotAllowed,
			Message: "Method not allowed",
		}
		errorResponse.ErrorMethodNotAllowed(w)
		return
	}

	// get the context
	ctx := req.Context()
	defer req.Body.Close()

	// parse the request body
	var teachersList []models.Teacher

	// parse the request body
	err := json.NewDecoder(req.Body).Decode(&teachersList)
	if err != nil {
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Invalid request body",
		}
		errorResponse.ErrorBadRequest(w)
		return
	}
	// validate the request body

	createdTeachersList := make([]*models.Teacher, 0, len(teachersList))

	for _, teacher := range teachersList {

		log.Println("Validating the teacher request body...")
		err = h.Validate.Struct(teacher)
		if err != nil {
			log.Println("Error validating the request body:", err)
			errorResponse := &errorResponse{
				Status:  http.StatusBadRequest,
				Message: "Invalid request body",
			}
			errorResponse.ErrorBadRequest(w)
			return
		}
		log.Println("Teacher validated successfully")
		// create the teacher
		err = h.Store.Teachers.Create(ctx, &teacher)
		if err != nil {
			if errors.Is(err, sqlconnect.ErrDuplicateEmail) || errors.Is(err, sqlconnect.ErrDuplicateFirstName) || errors.Is(err, sqlconnect.ErrDuplicateLastName) {
				errorResponse := &errorResponse{
					Status:  http.StatusConflict,
					Message: err.Error(),
				}
				errorResponse.Write(w)
				return
			}
			errorResponse := &errorResponse{
				Status:  http.StatusInternalServerError,
				Message: err.Error(),
			}
			errorResponse.ErrorInternalServer(w)
			return
		}
		log.Println("Teacher created:", teacher)
		createdTeachersList = append(createdTeachersList, &teacher)
	}
	// create a response
	response := &customResponse{
		Status:  http.StatusCreated,
		Message: "Teacher added successfully",
		Data:    createdTeachersList,
	}
	response.WriteJSONResponse(w)

	// mutex lock

	// defer teachersMutex.Unlock()
	// // get the teacher data from the request body

	// teacher.ID = nextIdTeacher
	// teacher.CreatedAt = time.Now()
	// teacher.UpdatedAt = time.Now()

	// err := json.NewDecoder(req.Body).Decode(&teacher)
	// if err != nil {
	// 	errorResponse := &errorResponse{
	// 		Status:  http.StatusBadRequest,
	// 		Message: "Invalid request body",
	// 	}
	// 	errorResponse.ErrorBadRequest(w)
	// 	return
	// }
	// // add the teacher to the teachers map
	// teachers[nextIdTeacher] = &teacher
	// nextIdTeacher++

}

// UpdateTeacherHandler Route
func (h *TeacherHandler) UpdateTeacherHandler(w http.ResponseWriter, req *http.Request) {

	// check if the method is PUT
	if req.Method != http.MethodPut {
		errorResponse := &errorResponse{
			Status:  http.StatusMethodNotAllowed,
			Message: "Method not allowed",
		}
		errorResponse.ErrorMethodNotAllowed(w)
		return
	}

	// get the context
	ctx := req.Context()
	defer req.Body.Close()

	idStr := strings.TrimPrefix(req.URL.Path, "/update-teacher/")
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		errBody := errorResponse{
			Status:  http.StatusBadRequest,
			Message: fmt.Sprintf("unable to convert id from string to int: %s", err.Error()),
		}
		errBody.ErrorBadRequest(w)
		return
	}
	var updateTeacher models.Teacher

	updateTeacher.ID = idInt

	err = json.NewDecoder(req.Body).Decode(&updateTeacher)
	if err != nil {
		errBody := errorResponse{
			Status:  http.StatusInternalServerError,
			Message: fmt.Sprintf("unable to decode the json: %s", err.Error()),
		}
		errBody.ErrorInternalServer(w)
		return
	}

	err = h.Store.Teachers.UpdateById(ctx, idInt, &updateTeacher)
	if err != nil {
		errBody := errorResponse{
			Status:  http.StatusInternalServerError,
			Message: fmt.Sprintf("unable to update the student: %s", err.Error()),
		}
		errBody.ErrorInternalServer(w)
		return
	}
	// set the response
	response := &customResponse{
		Status:  http.StatusAccepted,
		Message: "Teacher updated successfully",
		Data:    nil,
	}
	response.WriteJSONResponse(w)

}

// patch a teacher by id
func (h *TeacherHandler) PatchTeacherHandler(w http.ResponseWriter, req *http.Request) {

	// check if the method is PATCH
	if req.Method != http.MethodPatch {
		errorResponse := &errorResponse{
			Status:  http.StatusMethodNotAllowed,
			Message: "Method not allowed",
		}
		errorResponse.ErrorMethodNotAllowed(w)
		return
	}

	// get the context
	ctx := req.Context()
	defer req.Body.Close()

	idStr := req.PathValue("id")
	if idStr != "" {

		// idStr := strings.TrimPrefix(req.URL.Path, "/patch-teacher/")
		idInt, err := strconv.Atoi(idStr)
		if err != nil {
			errBody := errorResponse{
				Status:  http.StatusBadRequest,
				Message: fmt.Sprintf("unable to convert id from string to int: %s", err.Error()),
			}
			errBody.ErrorBadRequest(w)
			return
		}

		var patchTeacher map[string]interface{}

		err = json.NewDecoder(req.Body).Decode(&patchTeacher)
		if err != nil {
			errBody := errorResponse{
				Status:  http.StatusInternalServerError,
				Message: fmt.Sprintf("unable to decode the json: %s", err.Error()),
			}
			errBody.ErrorInternalServer(w)
			return
		}

		err = h.Store.Teachers.PatchById(ctx, idInt, patchTeacher)
		if err != nil {
			errBody := errorResponse{
				Status:  http.StatusInternalServerError,
				Message: fmt.Sprintf("unable to patch the teacher: %s", err.Error()),
			}
			errBody.ErrorInternalServer(w)
			return
		}
		// set the response
		response := &customResponse{
			Status:  http.StatusAccepted,
			Message: "Teacher patched successfully",
			Data:    nil,
		}
		response.WriteJSONResponse(w)
		return
	} else {
		var patchTeachers []map[string]interface{}

		err := json.NewDecoder(req.Body).Decode(&patchTeachers)
		if err != nil {
			errBody := errorResponse{
				Status:  http.StatusInternalServerError,
				Message: fmt.Sprintf("unable to decode the body json: %s", err.Error()),
			}
			errBody.ErrorInternalServer(w)
			return
		}

		log.Println("Patch teachers:", patchTeachers)
		err = h.Store.Teachers.PatchByIds(ctx, patchTeachers)
		if err != nil {
			errBody := errorResponse{
				Status:  http.StatusInternalServerError,
				Message: fmt.Sprintf("unable to patch the teachers: %s", err.Error()),
			}
			errBody.ErrorInternalServer(w)
			return
		}
		// set the response
		response := &customResponse{
			Status:  http.StatusAccepted,
			Message: "Teachers patched successfully",
		}
		response.WriteJSONResponse(w)
	}
}

// delete a teacher by id
func (h *TeacherHandler) DeleteTeacherHandler(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodDelete {
		errorResponse := &errorResponse{
			Status:  http.StatusMethodNotAllowed,
			Message: "Method not allowed",
		}
		errorResponse.ErrorMethodNotAllowed(w)
		return
	}

	ctx := req.Context()
	defer req.Body.Close()

	idStr := strings.TrimPrefix(req.URL.Path, "/delete-teacher/")
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		errBody := errorResponse{
			Status:  http.StatusBadRequest,
			Message: fmt.Sprintf("unable to convert id from string to int: %s", err.Error()),
		}
		errBody.ErrorBadRequest(w)
		return
	}

	err = h.Store.Teachers.DeleteById(ctx, idInt)
	if err != nil {
		errBody := errorResponse{
			Status:  http.StatusInternalServerError,
			Message: fmt.Sprintf("unable to delete the teacher: %s", err.Error()),
		}
		errBody.ErrorInternalServer(w)
		return
	}
	// set the response
	response := &customResponse{
		Status:  http.StatusNoContent,
		Message: "Teacher deleted successfully",
		Data:    nil,
	}
	response.WriteJSONResponse(w)
}

// delete multiple teachers by ids
func (h *TeacherHandler) DeleteMultipleTeachersHandler(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	defer req.Body.Close()

	var deleteTeachers []map[string]interface{}

	err := json.NewDecoder(req.Body).Decode(&deleteTeachers)
	if err != nil {
		errBody := errorResponse{
			Status:  http.StatusInternalServerError,
			Message: fmt.Sprintf("unable to decode the body json: %s", err.Error()),
		}
		errBody.ErrorInternalServer(w)
		return
	}
	err = h.Store.Teachers.DeleteByIds(ctx, deleteTeachers)
	if err != nil {
		errBody := errorResponse{
			Status:  http.StatusInternalServerError,
			Message: fmt.Sprintf("unable to delete the teachers: %s", err.Error()),
		}
		errBody.ErrorInternalServer(w)
		return
	}
	// set the response
	response := &customResponse{
		Status:  http.StatusNoContent,
		Message: "Teachers deleted successfully",
		Data:    nil,
	}
	response.WriteJSONResponse(w)
}
