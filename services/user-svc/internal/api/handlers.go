package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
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
	type responseStruct struct {
		Uuid         uuid.UUID `json:"uuid"`
		Email        string    `json:"email"`
		PasswordHash string    `json:"password"`
		Role         string    `json:"role"`
		IsActive     bool      `json:"is_active"`
		CreatedAt    time.Time `json:"created_at"`
		UpdatedAt    time.Time `json:"updated_at"`
	}

	decoder := json.NewDecoder(r.Body)
	reqParams := requestStruct{}
	err := decoder.Decode(&reqParams)
	if err != nil {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Cannot resolve provided json")
		return
	}
	// TODO: Hash the password !!!!
	user, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		Email:        reqParams.Email,
		PasswordHash: reqParams.Password,
		Role:         reqParams.Role,
		IsActive:     true,
	})
	respBody := responseStruct{
		Uuid:         user.Uuid,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Role:         user.Role,
		IsActive:     user.IsActive,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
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
