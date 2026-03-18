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

func main() {
	godotenv.Load()
	dbUrl := os.Getenv("DB_URL")

	db, err := sql.Open("postgres", dbUrl)
	if err != nil {
		log.Fatalf("Cannot connect to database: %s", err)
	}
	dbQueries := database.New(db)

	apiCfg := api.NewApiConfig(dbQueries)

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
	mux.HandleFunc("POST /api/v1/login", apiCfg.LoginUserHandler)

	log.Fatal(srv.ListenAndServe())
}
