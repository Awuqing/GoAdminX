package grpcserver

import (
	"context"

	"admin-server/global"
	"admin-server/model"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// userServiceServer 用户服务 gRPC 实现（简化版接口）
type userServiceServer struct{}

// RegisterUserService 注册用户服务
func RegisterUserService(s *grpc.Server) {
	// 注意：完整实现需要 protoc 生成代码后注册
	// 此处提供服务框架，protoc 生成后替换
	_ = &userServiceServer{}
}

// GetUser 获取用户
func (s *userServiceServer) GetUser(ctx context.Context, userID uint) (*model.User, error) {
	var user model.User
	if err := global.DB.Preload("Roles").First(&user, userID).Error; err != nil {
		return nil, status.Errorf(codes.NotFound, "user not found")
	}
	return &user, nil
}

// ListUsers 列表查询
func (s *userServiceServer) ListUsers(ctx context.Context, page, pageSize int, keyword string) ([]model.User, int64, error) {
	var users []model.User
	var total int64

	db := global.DB.Model(&model.User{})
	if keyword != "" {
		db = db.Where("username LIKE ? OR nickname LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	db.Count(&total)
	err := db.Preload("Roles").Offset((page - 1) * pageSize).Limit(pageSize).Find(&users).Error
	return users, total, err
}
