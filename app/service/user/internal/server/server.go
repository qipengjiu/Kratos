package server

import (
	v1 "helloworld/app/service/user/api/v1"
	"helloworld/app/service/user/internal/conf"
	"helloworld/app/service/user/internal/service"

	"github.com/go-kratos/kratos/v3/transport/grpc"
	"github.com/go-kratos/kratos/v3/transport/http"
	"github.com/google/wire"
)

// ProviderSet 是 server 层的 Wire 提供集。
var ProviderSet = wire.NewSet(
	NewGRPCServer,
	NewHTTPServer,
)

// NewGRPCServer 初始化 gRPC 服务器。
func NewGRPCServer(c *conf.Server, s *service.UserService) *grpc.Server {
	server := grpc.NewServer(
		grpc.Network(c.Grpc.Network),
		grpc.Address(c.Grpc.Addr),
		grpc.Timeout(c.Grpc.Timeout.AsDuration()),
	)
	v1.RegisterUserServiceServer(server, s)
	return server
}

// NewHTTPServer 初始化 HTTP 服务器。
func NewHTTPServer(c *conf.Server, s *service.UserService) *http.Server {
	server := http.NewServer(
		http.Network(c.Http.Network),
		http.Address(c.Http.Addr),
		http.Timeout(c.Http.Timeout.AsDuration()),
	)
	v1.RegisterUserServiceHTTPServer(server, s)
	return server
}
