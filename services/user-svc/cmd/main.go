package main

import (
	"database/sql"
	"log"
	"net"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"

	userpb "github.com/procodezero/video-platform/pkg/protos/user"
	"github.com/procodezero/video-platform/user-svc/internal/database"
	grpcserver "github.com/procodezero/video-platform/user-svc/internal/grpc"
)

func main() {
	godotenv.Load()

	dbUrl := os.Getenv("DB_URL")
	jwtSecret := os.Getenv("JWT_SECRET")
	port := os.Getenv("GRPC_PORT")
	if port == "" {
		port = "50051"
	}

	db, err := sql.Open("postgres", dbUrl)
	if err != nil {
		log.Fatalf("Cannot connect to database: %s", err)
	}
	defer db.Close()
	dbQueries := database.New(db)

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to lister on port %s: %v", port, err)
	}

	grpcServer := grpc.NewServer()

	userpb.RegisterUserServiceServer(grpcServer, grpcserver.New(dbQueries, jwtSecret))

	log.Printf("User service gRPC server listening on port %s", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve gRPC: %v", err)
	}
}
