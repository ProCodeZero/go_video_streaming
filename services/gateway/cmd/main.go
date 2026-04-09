package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/procodezero/video-platform/gateway/internal/middleware"
	"github.com/procodezero/video-platform/gateway/internal/proxy"
)

func main() {
	r := gin.Default()

	r.POST("/api/v1/login", proxy.SetupProxy("/api/v1/login"))
	r.POST("/api/v1/users", proxy.SetupProxy("/api/v1/users"))

	protected := r.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		protected.PUT("/api/v1/users", proxy.SetupProxy("/api/v1/users"))
		protected.PUT("/profile", proxy.SetupProxy("/api/v1/profile"))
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
