package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/Milua25/go_school_crm/internal/models"
	"github.com/Milua25/go_school_crm/internal/apperrors"
	"github.com/Milua25/go_school_crm/pkg/utils"
)

type TeacherHandler struct {
	Dependencies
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

	h.Logger.Info("URL:", "url", r.URL.String())
	h.Logger.Info("Query params:", "query", r.URL.Query())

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

		h.Logger.Debug("filter", "filter", filter)

		limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
		if err != nil {
			limit = 0
		}
		offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
		if err != nil {
			offset = 0
		}

		sortBy := r.URL.Query().Get("sort_by")
		h.Logger.Info("Sort by:", "sort_by", sortBy)

		sortByString := strings.Split(sortBy, ",")

		sortParams := &models.TeacherSortParams{
			SortBy: sortByString,
			Limit:  limit,
			Offset: offset,
		}

		teachersList, err := h.Store.Teachers.GetAll(ctx, filter, sortParams)
		if err != nil {
			h.Logger.Error("Error getting all teachers", "error", err)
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
		h.Logger.Debug("get teacher by id invalid id", "id", idStr, "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Invalid ID",
		}
		errorResponse.ErrorBadRequest(w)
		return
	}
	h.Logger.Debug("get teacher by id", "id", intId)

	teacher, err := h.Store.Teachers.GetById(ctx, intId)
	if err != nil {
		if errors.Is(err, apperrors.ErrTeacherNotFound) {
			errorResponse := &errorResponse{
				Status:  http.StatusNotFound,
				Message: "Teacher not found",
			}
			errorResponse.ErrorNotFound(w)
			return
		}
		h.Logger.Error("get teacher by id failed", "id", intId, "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusInternalServerError,
			Message: err.Error(),
		}
		errorResponse.ErrorInternalServer(w)
		return
	}
	h.Logger.Debug("teacher found", "id", teacher.ID)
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
		h.Logger.Warn("add teacher decode failed", "error", err)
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

		h.Logger.Debug("validating teacher request body")
		if err := h.Validate.Struct(teacher); err != nil {
			h.Logger.Error("Validation failed", "error", err)
			errorResponse := &errorResponse{
				Status:  http.StatusBadRequest,
				Message: "Validation failed",
				Details: utils.ExtractValidationErrors(err),
			}
			errorResponse.ErrorBadRequest(w)
			return
		}

		h.Logger.Debug("teacher validated")
		// create the teacher
		err = h.Store.Teachers.Create(ctx, &teacher)
		if err != nil {
			if errors.Is(err, apperrors.ErrTeacherDuplicateEmail) || errors.Is(err, apperrors.ErrTeacherDuplicateFirstName) || errors.Is(err, apperrors.ErrTeacherDuplicateLastName) {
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
		h.Logger.Info("teacher created", "id", teacher.ID)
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

	idStr := req.PathValue("id")
	if idStr == "" {
		idStr = strings.TrimPrefix(req.URL.Path, "/update-teachers/")
	}
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Debug("update teacher invalid id", "id", idStr, "error", err)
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
		h.Logger.Warn("update teacher decode failed", "id", idInt, "error", err)
		errBody := errorResponse{
			Status:  http.StatusInternalServerError,
			Message: fmt.Sprintf("unable to decode the json: %s", err.Error()),
		}
		errBody.ErrorInternalServer(w)
		return
	}

	err = h.Store.Teachers.UpdateById(ctx, idInt, &updateTeacher)
	if err != nil {
		h.Logger.Error("update teacher failed", "id", idInt, "error", err)
		errBody := errorResponse{
			Status:  http.StatusInternalServerError,
			Message: fmt.Sprintf("unable to update the student: %s", err.Error()),
		}
		errBody.ErrorInternalServer(w)
		return
	}
	h.Logger.Info("teacher updated", "id", idInt)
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
			h.Logger.Debug("patch teacher invalid id", "id", idStr, "error", err)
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
			h.Logger.Warn("patch teacher decode failed", "id", idInt, "error", err)
			errBody := errorResponse{
				Status:  http.StatusInternalServerError,
				Message: fmt.Sprintf("unable to decode the json: %s", err.Error()),
			}
			errBody.ErrorInternalServer(w)
			return
		}

		err = h.Store.Teachers.PatchById(ctx, idInt, patchTeacher)
		if err != nil {
			h.Logger.Error("patch teacher failed", "id", idInt, "error", err)
			errBody := errorResponse{
				Status:  http.StatusInternalServerError,
				Message: fmt.Sprintf("unable to patch the teacher: %s", err.Error()),
			}
			errBody.ErrorInternalServer(w)
			return
		}
		h.Logger.Info("teacher patched", "id", idInt)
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
			h.Logger.Warn("patch teachers batch decode failed", "error", err)
			errBody := errorResponse{
				Status:  http.StatusInternalServerError,
				Message: fmt.Sprintf("unable to decode the body json: %s", err.Error()),
			}
			errBody.ErrorInternalServer(w)
			return
		}

		h.Logger.Debug("patching teachers", "count", len(patchTeachers))
		err = h.Store.Teachers.PatchByIds(ctx, patchTeachers)
		if err != nil {
			h.Logger.Error("patch teachers batch failed", "error", err)
			errBody := errorResponse{
				Status:  http.StatusInternalServerError,
				Message: fmt.Sprintf("unable to patch the teachers: %s", err.Error()),
			}
			errBody.ErrorInternalServer(w)
			return
		}
		h.Logger.Info("teachers patched", "count", len(patchTeachers))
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

	idStr := req.PathValue("id")
	if idStr == "" {
		idStr = strings.TrimPrefix(req.URL.Path, "/delete-teachers/")
	}
	idInt, err := strconv.Atoi(idStr)
	if err != nil {
		h.Logger.Debug("delete teacher invalid id", "id", idStr, "error", err)
		errBody := errorResponse{
			Status:  http.StatusBadRequest,
			Message: fmt.Sprintf("unable to convert id from string to int: %s", err.Error()),
		}
		errBody.ErrorBadRequest(w)
		return
	}

	err = h.Store.Teachers.DeleteById(ctx, idInt)
	if err != nil {
		h.Logger.Error("delete teacher failed", "id", idInt, "error", err)
		errBody := errorResponse{
			Status:  http.StatusInternalServerError,
			Message: fmt.Sprintf("unable to delete the teacher: %s", err.Error()),
		}
		errBody.ErrorInternalServer(w)
		return
	}
	h.Logger.Info("teacher deleted", "id", idInt)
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
		h.Logger.Warn("delete teachers batch decode failed", "error", err)
		errBody := errorResponse{
			Status:  http.StatusInternalServerError,
			Message: fmt.Sprintf("unable to decode the body json: %s", err.Error()),
		}
		errBody.ErrorInternalServer(w)
		return
	}
	err = h.Store.Teachers.DeleteByIds(ctx, deleteTeachers)
	if err != nil {
		h.Logger.Error("delete teachers batch failed", "error", err)
		errBody := errorResponse{
			Status:  http.StatusInternalServerError,
			Message: fmt.Sprintf("unable to delete the teachers: %s", err.Error()),
		}
		errBody.ErrorInternalServer(w)
		return
	}
	h.Logger.Info("teachers deleted", "count", len(deleteTeachers))
	// set the response
	response := &customResponse{
		Status:  http.StatusNoContent,
		Message: "Teachers deleted successfully",
		Data:    nil,
	}
	response.WriteJSONResponse(w)
}

func (h *TeacherHandler) GetStudentIdByTeacherIdHandler(w http.ResponseWriter, req *http.Request) {
	teacherId := req.PathValue("id")
	if teacherId == "" {
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Teacher ID is required",
		}
		errorResponse.ErrorBadRequest(w)
		return
	}

	ctx := req.Context()
	h.Logger.Debug("getting students by teacher id", "teacher_id", teacherId)

	teacherIdInt, err := strconv.Atoi(teacherId)
	if err != nil {
		h.Logger.Debug("get students by teacher id invalid id", "teacher_id", teacherId, "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Invalid teacher ID",
		}
		errorResponse.ErrorBadRequest(w)
		return
	}

	students, err := h.Store.Teachers.GetStudentIdByTeacherId(ctx, teacherIdInt)

	if err != nil {
		if errors.Is(err, apperrors.ErrTeacherNotFound) {
			errorResponse := &errorResponse{
				Status:  http.StatusNotFound,
				Message: "Teacher not found",
			}
			errorResponse.ErrorNotFound(w)
			return
		}
		if errors.Is(err, apperrors.ErrClassHasNoTeacher) {
			errorResponse := &errorResponse{
				Status:  http.StatusNotFound,
				Message: "No teacher is assigned to that class",
			}
			errorResponse.ErrorNotFound(w)
			return
		}
		errorResponse := &errorResponse{
			Status:  http.StatusInternalServerError,
			Message: fmt.Sprintf("Unable to get students by teacher id: %s", err.Error()),
		}
		errorResponse.ErrorInternalServer(w)
		return
	}

	response := &customResponse{
		Status:  http.StatusOK,
		Message: "The number of students assigned to the teacher is " + strconv.Itoa(len(students)),
		Data:    students,
	}
	response.WriteJSONResponse(w)

}
