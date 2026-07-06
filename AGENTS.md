# Repository Guidelines

## 项目结构

B站风格单体仓库（Monorepo）——所有微服务共享同一个 Git 仓库，RPC 接口（`/api`）和公共库（`/pkg`）可跨服务复用。

```
api/<domain>/<version>/        Proto 定义与生成的存根。全局共享，不隶属于任何服务。
app/service/<name>/            单个微服务的根目录
  ├── cmd/                     入口 + Wire 依赖注入
  │   ├── main.go              启动入口
  │   └── wire.go + wire_gen.go  依赖注入脚本 + 生成代码
  ├── configs/                 运行时配置 (config.yaml)
  ├── internal/
  │   ├── conf/conf.proto      配置 proto（Server/Data），每个服务独立维护
  │   ├── dao/dao.go           数据访问层（数据库、缓存等外部资源）
  │   ├── model/model.go       数据模型对象（DO）+ 领域错误定义
  │   ├── service/service.go   胖业务管家（实现 proto 接口，直接调用 dao）
  │   └── server/http.go+grpc.go HTTP / gRPC 服务器 wiring
├── pkg/                       全公司通用组件（占位目录）
├── buf.gen.yaml               API proto 生成模板
├── buf.gen.service.yaml       服务级 conf proto 生成模板
```

### 目录层级说明

| 层级 | 职责 | 边界交互 | 禁止 |
|------|------|---------|------|
| service | 实现 proto 接口，业务规则收口 | DTO ↔ DO（model） | PO、存储客户端 |
| dao | 数据访问（DB/Cache/第三方） | DO ↔ PO | DTO、proto |
| model | 数据模型 + 领域错误 | pure struct | proto、存储 |
| conf | 配置 proto 生成 | config → Bootstrap/Server/Data | 业务逻辑 |
| server | HTTP/gRPC 路由注册 | transport ↔ service | 业务逻辑 |

### 依赖方向

```
client ──► service ──► dao ──► storage
                │          ▲
                ▼          │
              model (DO)───┘
```

- **service** import `api/...`（DTO）、`internal/model`（DO）、`internal/dao`。
- **dao** import `internal/model`（DO↔PO 转换）、`internal/conf`（配置）。
- **model** 只 import 标准库和 `github.com/go-kratos/kratos/v3/errors`，纯数据结构。
- **server** import `api/...`（注册）、`internal/service`（注入）、`internal/conf`（端口配置）。
- **cmd** 是唯一串联各层的地方，通过 Wire 注入。

### 单服务开发步骤

1. **Proto**: 定义 `api/<domain>/<version>/<name>.proto`，运行 `make api`。
2. **Model**: 在 `app/service/<name>/internal/model/` 声明 DO 结构体和错误常量。
3. **DAO**: 实现数据访问方法；用 `wire.NewSet(New)` 导出 Provider。
4. **Service**: 嵌入 `pb.Unimplemented<Name>Server`，用 `wire.Bind(new(pb.<Name>Server), new(*Service))` 声明接口实现，实现 RPC 方法并直接调用 dao。
5. **Server**: 创建 HTTP/gRPC Server，注册 `Register<Name>HTTPServer` 和 `Register<Name>Server`。
6. **Wire**: 在 `cmd/wire.go` 中 `wire.Build(dao.ProviderSet, service.ProviderSet, server.ProviderSet, newApp)`。
7. **生成**: `make generate` 重新生成 protobuf、conf.pb.go 和 wire_gen.go。
8. **验证**: `go build ./app/service/<name>/...` 编译通过，`go run ./app/service/<name>/...` 启动服务。

### 测试约定

- service 测试放在 `internal/service/*_test.go`。
- DAO 测试放在 `internal/dao/*_test.go`。
- Model 不包含业务逻辑，通常无需单独测试。

### 代码生成

通过 `make api` / `make config` / `make wire` / `make all` 生成。
永远不要手动编辑 `*.pb.go`、`*_grpc.pb.go`、`*_http.pb.go` 或 `wire_gen.go`。

### 命名约定

- 资源名: `<Resource>`（如 `User`）；集合 RPC: `List<Resource>s`。
- Dao 结构体: `*Dao`，Provider: `ProviderSet = wire.NewSet(New)`。
- Service 结构体: `*Service`，Provider: `ProviderSet = wire.NewSet(New, wire.Bind(...))`。
- 错误常量: `Err<Resource><Cause>`（如 `ErrUserNotFound`）。

### 提交规范

Conventional Commits: `feat:`, `fix:`, `refactor:`, `chore(deps):`, `docs:`, `test:`。
生成的代码与源文件在同一次 commit 中提交。
configs/config.yaml 中不放真实密钥。
