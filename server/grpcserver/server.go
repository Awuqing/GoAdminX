package grpcserver

import (
	"fmt"
	"net"

	"admin-server/global"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

// Server gRPC 服务器
type Server struct {
	server *grpc.Server
	port   int
}

// NewServer 创建 gRPC 服务器
func NewServer(port int) *Server {
	s := grpc.NewServer()

	// 注册反射服务（便于调试）
	reflection.Register(s)

	// 注册业务服务
	RegisterUserService(s)
	RegisterAuthService(s)

	return &Server{server: s, port: port}
}

// Start 启动 gRPC 服务器
func (s *Server) Start() error {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %w", s.port, err)
	}

	global.Logger.Info("gRPC server starting", zap.Int("port", s.port))
	return s.server.Serve(lis)
}

// Stop 停止 gRPC 服务器
func (s *Server) Stop() {
	s.server.GracefulStop()
}
