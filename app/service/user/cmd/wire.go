//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"log/slog"

	"helloworld/app/service/user/internal/conf"
	"helloworld/app/service/user/internal/dao"
	"helloworld/app/service/user/internal/server"
	"helloworld/app/service/user/internal/service"

	"github.com/go-kratos/kratos/v3"
	"github.com/google/wire"
)

// wireApp 初始化 kratos 应用，编织 dao / service / server 各层依赖。
func wireApp(*conf.Server, *conf.Data, *slog.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		dao.ProviderSet,
		service.ProviderSet,
		server.ProviderSet,
		newApp,
	))
}
