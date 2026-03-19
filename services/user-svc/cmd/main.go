package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/procodezero/video-platform/user-svc/internal/api"
	"github.com/procodezero/video-platform/user-svc/internal/database"
)

// TODO: Gotta think how to validate user's tokens for API requests to other services

// Update the POST /api/chirps endpoint. It is not an authenticated endpoint yet.
// To post a chirp, a user needs to have a valid JWT.
// The JWT will determine which user is posting the chirp.
// Use your GetBearerToken and ValidateJWT functions.
// If the JWT is invalid, return a 401 Unauthorized response.

func main() {
	godotenv.Load()
	dbUrl := os.Getenv("DB_URL")
	jwtSecret := os.Getenv("JWT_SECRET")

	db, err := sql.Open("postgres", dbUrl)
	if err != nil {
		log.Fatalf("Cannot connect to database: %s", err)
	}
	dbQueries := database.New(db)

	apiCfg := api.NewApiConfig(dbQueries, jwtSecret)

	mux := http.NewServeMux()
	srv := http.Server{
		Addr:    "127.0.0.1:42069",
		Handler: mux,
	}

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("You are welcome"))
	})
	mux.HandleFunc("GET /healthz", apiCfg.HealthCheckHandler)
	mux.HandleFunc("POST /api/v1/users", apiCfg.CreateUserHandler)

	// TODO: Update POST /api/login endpoint.
	// It should accept a new, optional expires_in_seconds field in the request body:

	// If it's specified by the client, use it as the expiration time.
	// If it's not specified, use a default expiration time of 1 hour.
	// If the client specified a number over 1 hour, use 1 hour as the expiration time.
	mux.HandleFunc("POST /api/v1/login", apiCfg.LoginUserHandler)

	log.Fatal(srv.ListenAndServe())
}
