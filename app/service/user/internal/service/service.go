package service

import (
	v1 "helloworld/app/service/user/api/v1"

	"github.com/google/wire"
)

// ProviderSet 是 service 层的 Wire 提供集。
var ProviderSet = wire.NewSet(
	NewUserService,
	// 告诉 Wire，将 *UserService 绑定到 v1.UserServiceServer 接口上
	wire.Bind(new(v1.UserServiceServer), new(*UserService)),
)
