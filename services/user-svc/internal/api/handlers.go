package api

import (
	"encoding/json"
	"fmt"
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
		Uuid         uuid.UUID `json:"uuid"`
		Email        string    `json:"email"`
		Role         string    `json:"role"`
		IsActive     bool      `json:"is_active"`
		CreatedAt    time.Time `json:"created_at"`
		AccessToken  string    `json:"access_token"`
		RefreshToken string    `json:"refresh_token"`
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
		cfg.ResponseWithError(w, http.StatusUnauthorized, "Cannot aquire the user from DB")
		return
	}

	passwordMatch, err := auth.CheckPasswordHash(reqParams.Password, dbUser.PasswordHash)
	if err != nil {
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Erorr hash comparing")
		return
	}

	if !passwordMatch {
		cfg.ResponseWithError(w, http.StatusUnauthorized, "Wrong password")
		return
	}

	accessToken, err := auth.MakeJWT(dbUser.Uuid, cfg.jwtSecret, time.Hour)
	if err != nil {
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Cannot create access token")
		return
	}

	// expire time is 30 days
	refreshToken, err := auth.MakeJWT(dbUser.Uuid, cfg.jwtSecret, 720*time.Hour)
	if err != nil {
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Cannot create refresh token")
		return
	}

	createParams := database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserUuid:  dbUser.Uuid,
		ExpiresAt: time.Now().Add(720 * time.Hour),
	}

	if err := cfg.db.CreateRefreshToken(r.Context(), createParams); err != nil {
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Cannot store refresh token in database")
		return
	}

	respBody := responseStruct{
		Status:  "success",
		Message: "Successfull login",
		Data: responseUserData{
			Uuid:         dbUser.Uuid,
			Email:        dbUser.Email,
			CreatedAt:    dbUser.UpdatedAt,
			Role:         dbUser.Role,
			IsActive:     dbUser.IsActive,
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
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

func (cfg *ApiConfig) TestHandler(w http.ResponseWriter, r *http.Request) {
	type reqStruct struct {
		TestString string `json:"string"`
	}

	type respStruct struct {
		AnswerString string `json:"answer"`
	}

	reqToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		cfg.ResponseWithError(w, http.StatusBadRequest, fmt.Sprint(err))
		return
	}

	if _, err := auth.ValidateJWT(reqToken, cfg.jwtSecret); err != nil {
		cfg.ResponseWithError(w, http.StatusBadRequest, fmt.Sprint(err))
		return
	}

	decoder := json.NewDecoder(r.Body)
	reqStr := reqStruct{}

	if err := decoder.Decode(&reqStr); err != nil {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Cannot resolve provided json")
		return
	}

	respBody := respStruct{
		AnswerString: "answer: " + reqStr.TestString,
	}
	jsonBody, err := json.Marshal(respBody)
	if err != nil {
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Cannot marshal json answer")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonBody)
}

func (cfg *ApiConfig) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	type respStruct struct {
		Token string `json:"token"`
	}
	reqToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		cfg.ResponseWithError(w, http.StatusBadRequest, fmt.Sprint(err))
		return
	}

	dbRefreshToken, err := cfg.db.GetRefreshToken(r.Context(), reqToken)
	if err != nil {
		cfg.ResponseWithError(w, http.StatusUnauthorized, fmt.Sprintf("Cannot get a token from the database: %v", err))
		return
	}
	if time.Now().Compare(dbRefreshToken.ExpiresAt) != -1 {
		cfg.ResponseWithError(w, http.StatusUnauthorized, "Refresh token expired")
		return
	}

	accessToken, err := auth.MakeJWT(dbRefreshToken.UserUuid, cfg.jwtSecret, time.Hour)
	if err != nil {
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Cannot create access token")
		return
	}
	resp := respStruct{
		Token: accessToken,
	}

	jsonBody, err := json.Marshal(resp)
	if err != nil {
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Cannot marshal json body")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonBody)
}

func (cfg *ApiConfig) RevokeHandler(w http.ResponseWriter, r *http.Request) {
	reqRefreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Cannot resolve provided token")
		return
	}

	if err := cfg.db.RevokeRefreshToken(r.Context(), reqRefreshToken); err != nil {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Cannot find provided token")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
