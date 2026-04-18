package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/Milua25/go_school_crm/internal/models"
	"github.com/Milua25/go_school_crm/pkg/utils"
)

type ExecutiveHandler struct {
	Dependencies
}

// executives Route Handler
func (h *ExecutiveHandler) GetExecutivesHandler(w http.ResponseWriter, r *http.Request) {
	h.Logger.Info("Getting All Executives")

	// get context from request
	ctx := r.Context()

	// get query parameters
	query := r.URL.Query()
	limit := query.Get("limit")
	offset := query.Get("offset")

	h.Logger.Info("Query Parameters", "limit", limit, "offset", offset)

	//Todo: implement filtering, sorting, and pagination logic here

	// Todo: fetch executives from the database using h.Store and handle any errors
	executives, err := h.Store.Executives.GetAll(ctx)
	if err != nil {
		h.Logger.Error("Failed to fetch executives", "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusInternalServerError,
			Message: "Error getting the executives",
		}
		errorResponse.ErrorInternalServer(w)
		return
	}
	response := &customResponse{
		Status:  http.StatusOK,
		Message: "Executives fetched successfully",
		Data:    executives,
	}
	response.WriteJSONResponse(w)
}

func (h *ExecutiveHandler) AddExecutivesHandler(w http.ResponseWriter, r *http.Request) {
	h.Logger.Info("Adding a new executive")

	// get context from request
	ctx := r.Context()

	defer r.Body.Close()

	// parse request body
	var executive *models.Executive

	if err := json.NewDecoder(r.Body).Decode(&executive); err != nil {
		h.Logger.Error("Failed to parse request body", "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Invalid request body",
		}
		errorResponse.ErrorBadRequest(w)
		return
	}
	// validate request body
	if err := h.Validate.Struct(executive); err != nil {
		h.Logger.Error("Validation failed", "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Validation failed",
			Details: utils.ExtractValidationErrors(err),
		}
		errorResponse.ErrorBadRequest(w)
		return
	}

	// Hash the password before storing it in the database
	if executive.Password == "" {
		h.Logger.Error("Password is required")
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Password is required",
		}
		errorResponse.ErrorBadRequest(w)
		return
	}

	// create a salt
	hashedPassword, err := utils.GenerateHashPassword(executive.Password)
	if err != nil {
		h.Logger.Error("Failed to hash password", "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusInternalServerError,
			Message: "Error creating the executive",
		}
		errorResponse.ErrorInternalServer(w)
		return
	}
	executive.Password = hashedPassword

	// Todo: implement logic to add executive to the database using h.Store and handle any errors
	if err := h.Store.Executives.Create(ctx, executive); err != nil {
		h.Logger.Error("Failed to create executive", "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusInternalServerError,
			Message: "Error creating the executive",
		}
		errorResponse.ErrorInternalServer(w)
		return
	}

	response := &customResponse{
		Status:  http.StatusCreated,
		Message: "Executive created successfully",
		Data:    executive,
	}
	response.WriteJSONResponse(w)

}

func (h *ExecutiveHandler) PatchExecutivesHandler(w http.ResponseWriter, r *http.Request) {}

func (h *ExecutiveHandler) GetOneExecutivesHandler(w http.ResponseWriter, r *http.Request) {}

func (h *ExecutiveHandler) PatchOneExecutivesHandler(w http.ResponseWriter, r *http.Request) {}

func (h *ExecutiveHandler) DeleteOneExecutivesHandler(w http.ResponseWriter, r *http.Request) {}

func (h *ExecutiveHandler) UpdateOnePasswordHandler(w http.ResponseWriter, r *http.Request) {}

func (h *ExecutiveHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	h.Logger.Info("Executive Login Attempt")
	// Data validation and authentication logic will be implemented here
	var executiveLoginRequest struct {
		Username string `json:"username" validate:"required"`
		// Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required"`
	}

	if err := json.NewDecoder(r.Body).Decode(&executiveLoginRequest); err != nil {
		h.Logger.Error("Failed to parse request body", "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Invalid request body",
		}
		errorResponse.ErrorBadRequest(w)
		return
	}
	defer r.Body.Close()

	if err := h.Validate.Struct(executiveLoginRequest); err != nil {
		h.Logger.Error("Validation failed", "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusBadRequest,
			Message: "Validation failed",
			Details: utils.ExtractValidationErrors(err),
		}
		errorResponse.ErrorBadRequest(w)
		return
	}
	// Todo: Search for the executive in the database using h.Store
	h.Logger.Info("Searching for executive in the database", "username", executiveLoginRequest.Username)
	executive, err := h.Store.Executives.GetByUsername(r.Context(), executiveLoginRequest.Username)
	if err != nil {
		h.Logger.Error("Failed to find executive", "error", err)
		errorResponse := &errorResponse{
			Status:  http.StatusUnauthorized,
			Message: "Invalid username or password",
		}
		errorResponse.ErrorUnauthorized(w)
		return
	}

	// Todo: Check if the user is active
	h.Logger.Debug("Checking if user is active or not")
	if executive.InactiveStatus {
		h.Logger.Error("Executive is not active", "username", executiveLoginRequest.Username)
		errorResponse := &errorResponse{
			Status:  http.StatusUnauthorized,
			Message: "Executive is not active",
		}
		errorResponse.ErrorUnauthorized(w)
		return
	}

	// Todo: verify the password
	h.Logger.Debug("Verifying password for executive", "username", executiveLoginRequest.Username)
	isValid := utils.CompareHashPassword(executive.Password, executiveLoginRequest.Password)
	if !isValid {
		h.Logger.Error("Invalid password", "username", executiveLoginRequest.Username)
		errorResponse := &errorResponse{
			Status:  http.StatusUnauthorized,
			Message: "Invalid username or password",
		}
		errorResponse.ErrorUnauthorized(w)
		return
	}

	// Todo: generate and return a JWT token if authentication is successful
	tokenString, err := utils.GenerateJWT(executive.ID, executive.Username, executive.Role, h.Dependencies.JWTConfig.SecretKey, h.Dependencies.JWTConfig.ExpTime)
	// if err != nil {
	// 	h.Logger.Error("Failed to generate JWT token", "error", err)
	// 	errorResponse := &errorResponse{
	// 		Status:  http.StatusInternalServerError,
	// 		Message: "Error generating authentication token",
	// 	}
	// 	errorResponse.ErrorInternalServer(w)
	// 	return
	// }

	// Todo: send token as a response to the client
	http.SetCookie(w, &http.Cookie{
		Name:     "Beaer",
		Value:    tokenString,
		HttpOnly: true,
		Secure:   true,
		Expires:  time.Now().Add(24 * time.Hour),
	})
	response := &customResponse{
		Status:  http.StatusOK,
		Message: "Login successful",
		Data:    map[string]string{"token": tokenString},
	}
	response.WriteJSONResponse(w)
}
