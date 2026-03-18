package api

import (
	"encoding/json"
	"net/http"
	"net/mail"
	"time"

	"github.com/google/uuid"
	"github.com/procodezero/video-platform/user-svc/internal/auth"
	"github.com/procodezero/video-platform/user-svc/internal/database"
)

func (cfg *ApiConfig) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func (cfg *ApiConfig) CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	type requestStruct struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	type responseUserData struct {
		Uuid      uuid.UUID `json:"uuid"`
		Email     string    `json:"email"`
		Role      string    `json:"role"`
		IsActive  bool      `json:"is_active"`
		CreatedAt time.Time `json:"created_at"`
	}
	type responseStruct struct {
		Status  string           `json:"status"`
		Message string           `json:"message"`
		Data    responseUserData `json:"data"`
	}

	decoder := json.NewDecoder(r.Body)
	reqParams := requestStruct{}
	err := decoder.Decode(&reqParams)
	if err != nil {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Cannot resolve provided json")
		return
	}

	// Required fields validation
	if reqParams.Email == "" {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Email is required")
		return
	}
	if reqParams.Password == "" {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Password is required")
		return
	}
	if reqParams.Role == "" {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Role is required")
		return
	}

	// Email format validation
	if _, err := mail.ParseAddress(reqParams.Email); err != nil {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Invalid email format")
		return
	}

	// Password strength validation
	if len(reqParams.Password) < 8 {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Password must be al least 8 characters long")
		return
	}

	// Role validation
	allowedRoles := map[string]bool{"admin": true, "user": true}
	if !allowedRoles[reqParams.Role] {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Invalid role specified")
		return
	}

	hashedPassword, err := auth.HashPassword(reqParams.Password)

	if err != nil {
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Error marshalling database data")
		return
	}

	user, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		Email:        reqParams.Email,
		PasswordHash: hashedPassword,
		Role:         reqParams.Role,
		IsActive:     true,
	})

	respBody := responseStruct{
		Status:  "success",
		Message: "User created successfully.",
		Data: responseUserData{
			Uuid:      user.Uuid,
			Email:     user.Email,
			Role:      user.Role,
			IsActive:  user.IsActive,
			CreatedAt: user.CreatedAt,
		},
	}

	data, err := json.Marshal(respBody)
	if err != nil {
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Error marshalling database data")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(data)
}

func (cfg *ApiConfig) LoginUserHandler(w http.ResponseWriter, r *http.Request) {
	type requestStruct struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	type responseUserData struct {
		Uuid      uuid.UUID `json:"uuid"`
		Email     string    `json:"email"`
		Role      string    `json:"role"`
		IsActive  bool      `json:"is_active"`
		CreatedAt time.Time `json:"created_at"`
	}
	type responseStruct struct {
		Status  string           `json:"status"`
		Message string           `json:"message"`
		Data    responseUserData `json:"data"`
	}

	decoder := json.NewDecoder(r.Body)
	reqParams := requestStruct{}
	err := decoder.Decode(&reqParams)
	if err != nil {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Cannot resolve provided json")
		return
	}

	// Required fields validation
	if reqParams.Email == "" {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Email is required")
		return
	}
	if reqParams.Password == "" {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Password is required")
		return
	}

	dbUser, err := cfg.db.GetUserByEmail(r.Context(), reqParams.Email)

	if err != nil {
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Cannot aquire the user from DB")
		return
	}

	passwordMatch, err := auth.CheckPasswordHash(reqParams.Password, dbUser.PasswordHash)

	if err != nil {
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Erorr hash comparing")
		return
	}

	if !passwordMatch {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Wrong password")
		return
	}

	respBody := responseStruct{
		Status:  "success",
		Message: "Successfull login",
		Data: responseUserData{
			Uuid:      dbUser.Uuid,
			Email:     dbUser.Email,
			CreatedAt: dbUser.UpdatedAt,
			Role:      dbUser.Role,
			IsActive:  dbUser.IsActive,
		},
	}
	jsonBody, err := json.Marshal(respBody)

	if err != nil {
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Error marshalling JSON response")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonBody)
}
