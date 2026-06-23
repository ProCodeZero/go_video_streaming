package handlers

import (
	"github.com/gin-gonic/gin"
	grpcclient "github.com/procodezero/video-platform/gateway/internal/grpc"
	userpb "github.com/procodezero/video-platform/pkg/protos/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"net/http"
)

func Register(client *grpcclient.UserClient) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req userpb.RegisterRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}
		resp, err := client.Service().Register(ctx.Request.Context(), &req)
		if err != nil {
			handleGRPCError(ctx, err)
			return
		}
		ctx.JSON(http.StatusCreated, resp)
	}
}

func Login(client *grpcclient.UserClient) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req userpb.LoginRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}

		resp, err := client.Service().Login(ctx.Request.Context(), &req)
		if err != nil {
			handleGRPCError(ctx, err)
			return
		}
		ctx.JSON(http.StatusOK, resp)
	}
}

func UpdateUser(client *grpcclient.UserClient) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req userpb.UpdateUserRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}

		authUUID := ctx.GetHeader("X-User-UUID")
		authRole := ctx.GetHeader("X-User-Role")

		if req.UserUuid == "" {
			req.UserUuid = authUUID
		} else if req.UserUuid != authUUID && authRole != "admin" {
			ctx.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}

		resp, err := client.Service().UpdateUser(ctx.Request.Context(), &req)
		if err != nil {
			handleGRPCError(ctx, err)
			return
		}
		ctx.JSON(http.StatusOK, resp)
	}
}

func handleGRPCError(c *gin.Context, err error) {
	if s, ok := status.FromError(err); ok {
		switch s.Code() {
		case codes.InvalidArgument:
			c.JSON(http.StatusBadRequest, gin.H{"error": s.Message()})
		case codes.Unauthenticated:
			c.JSON(http.StatusUnauthorized, gin.H{"error": s.Message()})
		case codes.AlreadyExists:
			c.JSON(http.StatusConflict, gin.H{"error": s.Message()})
		case codes.NotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": s.Message()})
		case codes.PermissionDenied:
			c.JSON(http.StatusForbidden, gin.H{"error": s.Message()})
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": s.Message()})
		}
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

// Refresh handles POST /api/v1/auth/refresh
func Refresh(client *grpcclient.UserClient) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req userpb.RefreshRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}

		resp, err := client.Service().Refresh(ctx.Request.Context(), &req)
		if err != nil {
			handleGRPCError(ctx, err)
			return
		}

		ctx.JSON(http.StatusOK, resp)
	}
}

// Revoke handles POST /api/v1/auth/revoke
func Revoke(client *grpcclient.UserClient) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var req userpb.RevokeRequest
		if err := ctx.ShouldBindJSON(&req); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}

		resp, err := client.Service().Revoke(ctx.Request.Context(), &req)
		if err != nil {
			handleGRPCError(ctx, err)
			return
		}

		ctx.JSON(http.StatusOK, resp)
	}
}

// HealthCheck handles GET /healthz
func HealthCheck(client *grpcclient.UserClient) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// HealthCheck does not require a request body, so we pass an empty struct
		resp, err := client.Service().HealthCheck(ctx.Request.Context(), &userpb.HealthCheckRequest{})
		if err != nil {
			handleGRPCError(ctx, err)
			return
		}

		ctx.JSON(http.StatusOK, resp)
	}
}
