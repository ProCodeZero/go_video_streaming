package api

import (
	"encoding/json"
	"log"
	"net/http"
	"net/mail"
	"time"

	"github.com/google/uuid"
	"github.com/procodezero/video-platform/pkg/auth"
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
		log.Printf("Error decoding JSON in CreateUserHandler: %v", err)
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
		log.Printf("Invalid email format: %v", err)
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
		log.Printf("Invalid role specified: %s", reqParams.Role)
		cfg.ResponseWithError(w, http.StatusBadRequest, "Invalid role specified")
		return
	}

	hashedPassword, err := auth.HashPassword(reqParams.Password)

	if err != nil {
		log.Printf("Error hashing password: %v", err)
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Error hashing the password")
		return
	}

	user, err := cfg.db.CreateUser(r.Context(), database.CreateUserParams{
		Email:        reqParams.Email,
		PasswordHash: hashedPassword,
		Role:         reqParams.Role,
		IsActive:     true,
	})
	if err != nil {
		log.Printf("Error creating user in database: %v", err)
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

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
		log.Printf("Error marshaling response in CreateUserHandler: %v", err)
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
		log.Printf("Error decoding JSON in LoginUserHandler: %v", err)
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
		log.Printf("Error fetching user from database: %v", err)
		cfg.ResponseWithError(w, http.StatusUnauthorized, "Cannot aquire the user from DB")
		return
	}

	passwordMatch, err := auth.CheckPasswordHash(reqParams.Password, dbUser.PasswordHash)
	if err != nil {
		log.Printf("Error comparing password hash: %v", err)
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Erorr hash comparing")
		return
	}

	if !passwordMatch {
		log.Printf("Password mismatch for user: %s", reqParams.Email)
		cfg.ResponseWithError(w, http.StatusUnauthorized, "Wrong password")
		return
	}

	accessToken, err := auth.MakeJWT(dbUser.Uuid, dbUser.Role, cfg.jwtSecret, time.Hour)
	if err != nil {
		log.Printf("Error creating access token: %v", err)
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Cannot create access token")
		return
	}

	// expire time is 30 days
	refreshToken, err := auth.MakeJWT(dbUser.Uuid, dbUser.Role, cfg.jwtSecret, 720*time.Hour)
	if err != nil {
		log.Printf("Error creating refresh token: %v", err)
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Cannot create refresh token")
		return
	}

	createParams := database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserUuid:  dbUser.Uuid,
		ExpiresAt: time.Now().Add(720 * time.Hour),
	}

	if err := cfg.db.CreateRefreshToken(r.Context(), createParams); err != nil {
		log.Printf("Error storing refresh token in database: %v", err)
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
		log.Printf("Error marshaling JSON response in LoginUserHandler: %v", err)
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
		log.Printf("Error getting bearer token in TestHandler: %v", err)
		cfg.ResponseWithError(w, http.StatusBadRequest, "Invalid or missing authorization token")
		return
	}

	if _, _, err := auth.ValidateJWT(reqToken, cfg.jwtSecret); err != nil {
		log.Printf("Error validating JWT in TestHandler: %v", err)
		cfg.ResponseWithError(w, http.StatusBadRequest, "Invalid token")
		return
	}

	decoder := json.NewDecoder(r.Body)
	reqStr := reqStruct{}

	if err := decoder.Decode(&reqStr); err != nil {
		log.Printf("Error decoding JSON in TestHandler: %v", err)
		cfg.ResponseWithError(w, http.StatusBadRequest, "Cannot resolve provided json")
		return
	}

	respBody := respStruct{
		AnswerString: "answer: " + reqStr.TestString,
	}
	jsonBody, err := json.Marshal(respBody)
	if err != nil {
		log.Printf("Error marshaling JSON answer in TestHandler: %v", err)
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Cannot marshal json answer")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(jsonBody)
}

func (cfg *ApiConfig) UpdateUserHandler(w http.ResponseWriter, r *http.Request) {
	type requestBody struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	type responseBody struct {
		Uuid      uuid.UUID `json:"uuid"`
		Email     string    `json:"email"`
		Role      string    `json:"role"`
		IsActive  bool      `json:"is_active"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
	}

	var userUUID uuid.UUID
	var err error

	trustedUUID := r.Header.Get("X-User-UUID")
	if trustedUUID != "" {
		userUUID, err = uuid.Parse(trustedUUID)
		if err != nil {
			log.Printf("Invalid X-User-UUID header format: %v", err)
			cfg.ResponseWithError(w, http.StatusUnauthorized, "Invalid user identity header")
			return
		}
	} else {
		reqAccessToken, err := auth.GetBearerToken(r.Header)
		if err != nil {
			log.Printf("Error getting bearer token in UpdateUserHandler: %v", err)
			cfg.ResponseWithError(w, http.StatusUnauthorized, "Invalid or missing authorization token")
			return
		}

		userUUID, _, err = auth.ValidateJWT(reqAccessToken, cfg.jwtSecret)
		if err != nil {
			log.Printf("Error validating JWT in UpdateUserHandler: %v", err)
			cfg.ResponseWithError(w, http.StatusUnauthorized, "Invalid token")
			return
		}
	}

	decoder := json.NewDecoder(r.Body)
	reqBody := requestBody{}
	if err := decoder.Decode(&reqBody); err != nil {
		log.Printf("Error decoding JSON in UpdateUserHandler: %v", err)
		cfg.ResponseWithError(w, http.StatusBadRequest, "Cannot resolve provided json")
		return
	}

	if reqBody.Email == "" && reqBody.Password == "" {
		cfg.ResponseWithError(w, http.StatusBadRequest, "Email or password has to be provided")
		return
	}

	if reqBody.Email != "" {
		if _, err := mail.ParseAddress(reqBody.Email); err != nil {
			log.Printf("Invalid email format in update: %v", err)
			cfg.ResponseWithError(w, http.StatusBadRequest, "Invalid email format")
			return
		}
	}

	var hashedPassword string
	if reqBody.Password != "" {
		// Password strength validation
		if len(reqBody.Password) < 8 {
			cfg.ResponseWithError(w, http.StatusBadRequest, "Password must be at least 8 characters long")
			return
		}
		var hashErr error
		hashedPassword, hashErr = auth.HashPassword(reqBody.Password)
		if hashErr != nil {
			log.Printf("Error hashing password in UpdateUserHandler: %v", hashErr)
			cfg.ResponseWithError(w, http.StatusInternalServerError, "Error hashing the password")
			return
		}
	}

	updatedUser, err := cfg.db.UpdateUser(r.Context(), database.UpdateUserParams{
		Uuid:         userUUID,
		Email:        reqBody.Email,
		PasswordHash: hashedPassword,
	})
	if err != nil {
		log.Printf("Error updating user in db: %v", err)
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Error updating user in db")
		return
	}

	respBody := responseBody{
		Uuid:      updatedUser.Uuid,
		Email:     updatedUser.Email,
		Role:      updatedUser.Role,
		IsActive:  updatedUser.IsActive,
		CreatedAt: updatedUser.CreatedAt,
		UpdatedAt: updatedUser.UpdatedAt,
	}
	jsonBody, err := json.Marshal(respBody)
	if err != nil {
		log.Printf("Error marshaling response in UpdateUserHandler: %v", err)
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Failed to prepare response")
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
		log.Printf("Error getting bearer token in RefreshHandler: %v", err)
		cfg.ResponseWithError(w, http.StatusBadRequest, "Invalid or missing authorization token")
		return
	}

	dbRefreshToken, err := cfg.db.GetRefreshToken(r.Context(), reqToken)
	if err != nil {
		log.Printf("Error getting refresh token from database: %v", err)
		cfg.ResponseWithError(w, http.StatusUnauthorized, "Invalid refresh token")
		return
	}
	if time.Now().Compare(dbRefreshToken.ExpiresAt) != -1 {
		log.Printf("Refresh token expired for user: %v", dbRefreshToken.UserUuid)
		cfg.ResponseWithError(w, http.StatusUnauthorized, "Refresh token expired")
		return
	}

	dbUser, err := cfg.db.GetUserByUUID(r.Context(), dbRefreshToken.UserUuid)
	if err != nil {
		log.Printf("Error fetching user for refresh: %v", err)
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Cannot fetch user")
	}

	accessToken, err := auth.MakeJWT(dbRefreshToken.UserUuid, dbUser.Role, cfg.jwtSecret, time.Hour)
	if err != nil {
		log.Printf("Error creating access token in RefreshHandler: %v", err)
		cfg.ResponseWithError(w, http.StatusInternalServerError, "Cannot create access token")
		return
	}
	resp := respStruct{
		Token: accessToken,
	}

	jsonBody, err := json.Marshal(resp)
	if err != nil {
		log.Printf("Error marshaling JSON body in RefreshHandler: %v", err)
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
		log.Printf("Error resolving provided token in RevokeHandler: %v", err)
		cfg.ResponseWithError(w, http.StatusBadRequest, "Cannot resolve provided token")
		return
	}

	if err := cfg.db.RevokeRefreshToken(r.Context(), reqRefreshToken); err != nil {
		log.Printf("Error revoking refresh token: %v", err)
		cfg.ResponseWithError(w, http.StatusBadRequest, "Cannot find provided token")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
