package grpcserver

import (
	"context"

	"admin-server/global"
	"admin-server/middleware"
	"admin-server/model"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"golang.org/x/crypto/bcrypt"
)

// authServiceServer 认证服务 gRPC 实现
type authServiceServer struct{}

// RegisterAuthService 注册认证服务
func RegisterAuthService(s *grpc.Server) {
	_ = &authServiceServer{}
}

// Login gRPC 登录
func (s *authServiceServer) Login(ctx context.Context, username, password string) (string, uint, error) {
	var user model.User
	if err := global.DB.Where("username = ?", username).First(&user).Error; err != nil {
		return "", 0, status.Errorf(codes.Unauthenticated, "user not found")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", 0, status.Errorf(codes.Unauthenticated, "invalid password")
	}

	if user.Status != 1 {
		return "", 0, status.Errorf(codes.PermissionDenied, "user disabled")
	}

	token, err := middleware.GenerateToken(user.ID, user.Username, user.UUID)
	if err != nil {
		return "", 0, status.Errorf(codes.Internal, "failed to generate token")
	}

	return token, user.ID, nil
}

// ValidateToken gRPC Token 验证
func (s *authServiceServer) ValidateToken(ctx context.Context, tokenString string) (bool, uint, string, error) {
	claims, err := middleware.ParseToken(tokenString)
	if err != nil {
		return false, 0, "", nil
	}

	if middleware.IsTokenBlacklisted(tokenString) {
		return false, 0, "", nil
	}

	return true, claims.UserID, claims.Username, nil
}
