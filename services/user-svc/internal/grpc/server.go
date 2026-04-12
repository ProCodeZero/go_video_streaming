package grpc

import (
	"context"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/procodezero/video-platform/pkg/auth"
	"github.com/procodezero/video-platform/pkg/protos/user"
	"github.com/procodezero/video-platform/user-svc/internal/database"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	user.UnimplementedUserServiceServer
	DB        *database.Queries
	JWTSecret string
}

func New(db *database.Queries, jwtSecret string) *Server {
	return &Server{DB: db, JWTSecret: jwtSecret}
}

func (s *Server) Register(ctx context.Context, req *user.RegisterRequest) (*user.RegisterResponse, error) {

	// Required fields validation
	if req.Email == "" {
		return nil, status.Errorf(codes.InvalidArgument, "email is required")
	}
	if req.Password == "" {
		return nil, status.Errorf(codes.InvalidArgument, "password is required")
	}
	if req.Role == "" {
		return nil, status.Errorf(codes.InvalidArgument, "role is required")
	}
	if len(req.Password) < 8 {
		return nil, status.Errorf(codes.InvalidArgument, "password must be at least 8 characters")
	}
	if req.Role != "user" && req.Role != "admin" {
		return nil, status.Errorf(codes.InvalidArgument, "invalid role")
	}

	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		log.Printf("[gRPC] Error hashing password: %v", err)
		return nil, status.Errorf(codes.Internal, "failed to hash password")
	}

	dbUser, err := s.DB.CreateUser(ctx, database.CreateUserParams{
		Email:        req.Email,
		PasswordHash: hashedPassword,
		Role:         req.Role,
		IsActive:     true,
	})
	if err != nil {
		return nil, status.Errorf(codes.AlreadyExists, "user with this email already exitsts")
	}

	return &user.RegisterResponse{
		Status:  "success",
		Message: "Login successful",
		Data: &user.User{
			Uuid:      dbUser.Uuid.String(),
			Email:     dbUser.Email,
			Role:      dbUser.Role,
			IsActive:  dbUser.IsActive,
			CreatedAt: timestamppb.New(dbUser.CreatedAt),
		},
	}, nil
}
func (s *Server) Login(ctx context.Context, req *user.LoginRequest) (*user.LoginResponse, error) {
	if req.Email == "" || req.Password == "" {
		return nil, status.Errorf(codes.InvalidArgument, "email and password are required")
	}

	dbUser, err := s.DB.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid credentials")
	}

	match, err := auth.CheckPasswordHash(req.Password, dbUser.PasswordHash)
	if err != nil || !match {
		return nil, status.Errorf(codes.Unauthenticated, "invalid credentials")
	}

	accessToken, err := auth.MakeJWT(dbUser.Uuid, dbUser.Role, s.JWTSecret, time.Hour)
	if err != nil || !match {
		return nil, status.Errorf(codes.Internal, "failed to generate access token")
	}

	refreshToken, err := auth.MakeJWT(dbUser.Uuid, dbUser.Role, s.JWTSecret, 720*time.Hour)
	if err != nil || !match {
		return nil, status.Errorf(codes.Internal, "failed to generate refresh token")
	}

	err = s.DB.CreateRefreshToken(ctx, database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserUuid:  dbUser.Uuid,
		ExpiresAt: time.Now().Add(720 * time.Hour),
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to store refresh token")
	}

	return &user.LoginResponse{
		Status:  "success",
		Message: "Login successful",
		LoginData: &user.LoginData{
			Uuid:         dbUser.Uuid.String(),
			Email:        dbUser.Email,
			Role:         dbUser.Role,
			IsActive:     dbUser.IsActive,
			AccessToken:  accessToken,
			RefreshToken: refreshToken,
			CreatedAt:    timestamppb.New(dbUser.CreatedAt),
		},
	}, nil
}

func (s *Server) UpdateUser(ctx context.Context, req *user.UpdateUserRequest) (*user.UpdateUserResponse, error) {
	userUUID, err := uuid.Parse(req.UserUuid)
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid user_uuid format")
	}

	if req.Email == "" && req.Password == "" {
		return nil, status.Errorf(codes.InvalidArgument, "email or password must be provided")
	}

	var hashedPassword string
	if req.Password != "" {
		if len(req.Password) < 8 {
			return nil, status.Errorf(codes.InvalidArgument, "password must be at least 8 characters")
		}
		hashedPassword, err = auth.HashPassword(req.Password)
		if err != nil {
			return nil, status.Errorf(codes.Internal, "failed to hash password")
		}
	}

	// The underlying SQL uses COALESCE. Empty strings will not overwrite existing values.
	updatedUser, err := s.DB.UpdateUser(ctx, database.UpdateUserParams{
		Uuid:         userUUID,
		Email:        req.Email,
		PasswordHash: hashedPassword,
		Role:         "",    // Not updated via this RPC
		IsActive:     false, // Not updated via this RPC
	})
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update user")
	}

	return &user.UpdateUserResponse{
		Uuid:      updatedUser.Uuid.String(),
		Email:     updatedUser.Email,
		Role:      updatedUser.Role,
		IsActive:  updatedUser.IsActive,
		CreatedAt: timestamppb.New(updatedUser.CreatedAt),
		UpdatedAt: timestamppb.New(updatedUser.UpdatedAt),
	}, nil
}

func (s *Server) Refresh(ctx context.Context, req *user.RefreshRequest) (*user.RefreshResponse, error) {
	if req.RefreshToken == "" {
		return nil, status.Errorf(codes.InvalidArgument, "refresh token is required")
	}

	dbToken, err := s.DB.GetRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, status.Errorf(codes.Unauthenticated, "invalid refresh token")
	}

	if time.Now().After(dbToken.ExpiresAt) {
		return nil, status.Errorf(codes.Unauthenticated, "refresh token expired")
	}

	dbUser, err := s.DB.GetUserByUUID(ctx, dbToken.UserUuid)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to fetch user data")
	}

	accessToken, err := auth.MakeJWT(dbUser.Uuid, dbUser.Role, s.JWTSecret, time.Hour)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to generate access token")
	}

	return &user.RefreshResponse{
		AccessToken: accessToken,
	}, nil
}

func (s *Server) Revoke(ctx context.Context, req *user.RevokeRequest) (*user.RevokeResponse, error) {
	if req.RefreshToken == "" {
		return nil, status.Errorf(codes.InvalidArgument, "refresh token is required")
	}

	err := s.DB.RevokeRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "token not found or already revoked")
	}

	return &user.RevokeResponse{
		Status:  "success",
		Message: "Token successfully revoked",
	}, nil
}

func (s *Server) HealthCheck(ctx context.Context, req *user.HealthCheckRequest) (*user.HealthCheckResponse, error) {
	return &user.HealthCheckResponse{
		Status:  "ok",
		Message: "User service working",
	}, nil
}
