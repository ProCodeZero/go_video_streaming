package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/procodezero/video-platform/gateway/internal/grpc"
	"github.com/procodezero/video-platform/gateway/internal/handlers"
	"github.com/procodezero/video-platform/gateway/internal/middleware"
)

func main() {
	grpcAddr := os.Getenv("USER_SVC_GRPC_ADDR")
	if grpcAddr == "" {
		grpcAddr = "localhost:50051"
	}

	userClient, err := grpc.NewUserClient(grpcAddr)
	if err != nil {
		log.Fatalf("Failed to connect to user service gRPC: %v", err)
	}
	defer userClient.Close()

	r := gin.Default()

	r.POST("/api/v1/users", handlers.Register(userClient))
	r.POST("/api/v1/login", handlers.Login(userClient))

	r.POST("/api/v1/auth/refresh", handlers.Refresh(userClient))
	r.GET("/healthz", handlers.HealthCheck(userClient))

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.PUT("/api/v1/users", handlers.UpdateUser(userClient))
		protected.POST("/api/v1/auth/revoke", handlers.Revoke(userClient))
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Gateway starting on port %s", port)
	if err := r.Run("127.0.0.1:" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
