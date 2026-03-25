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
	mux.HandleFunc("PUT /api/v1/users", apiCfg.UpdateUserHandler)
	mux.HandleFunc("POST /api/v1/users", apiCfg.CreateUserHandler)
	mux.HandleFunc("POST /api/v1/login", apiCfg.LoginUserHandler)

	mux.HandleFunc("POST /api/v1/test", apiCfg.TestHandler)

	mux.HandleFunc("POST /api/v1/refresh", apiCfg.RefreshHandler)
	mux.HandleFunc("POST /api/v1/revoke", apiCfg.RevokeHandler)

	log.Fatal(srv.ListenAndServe())
}
