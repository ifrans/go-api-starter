# Go API Starter

**简体中文** · [English](README.en.md)

<!-- starter -->
使用 Go、Hertz 和 GoFrame 的 API 脚手架。创建项目时指定新的 Go 模块路径和一个尚不存在的目录，父目录须已存在。

```sh
go run ./scripts/newproject example.com/team/shop-api ../shop-api
cd ../shop-api
```

项目生成器、模板生成测试与 `make smoke` 仅保留在本仓库。新项目保留模块生成器和业务 CI。模板版本记录在 [.starter-version](.starter-version)，新项目会保留创建时的版本号。

维护模板时同步更新 scripts/newproject/files.txt。运行 `make smoke` 会在临时目录创建项目，先检查并构建空项目，再添加 user 和 payment 模块并重复验证。完整性校验使用 `make check`。

<!-- application -->

## 启动

需要 Go 1.25.6 或更高版本。从项目根目录执行以下命令。默认无需 PostgreSQL 或 Redis。

```sh
make check
make run
```

另开终端验证服务。

```sh
curl http://127.0.0.1:8888/ping
curl http://127.0.0.1:8888/ready
```

默认只注册以上两个公开接口。前者检查进程，后者检查已启用的外部连接。服务不会自动建表或执行迁移。

## 业务开发

```sh
make module name=order
make check
make build
```

模块名以小写字母开头，可含数字和下划线，已有目录不会被覆盖。生成器创建 DTO、Handler、Service、路由及测试。生成的 detail 接口只校验并回显 publicId。发布前请接入业务逻辑、权限控制和错误映射，并更新中英文 OpenAPI。

| 命令 | 用途 |
|---|---|
| `make check` | 检查格式、依赖、go vet 和测试 |
| `make build` | 构建 bin/api |
| `make dao tables=表名` | 使用本地 GoFrame CLI 为指定表生成代码 |
| `go test -race ./...` | 运行竞态检测 |

没有 Make 时可直接使用 `go run ./scripts/newmodule order`、`go test ./...` 和 `go run .`。

## 配置与部署

开发、测试、生产分别使用 `APP_ENV=dev`、`test`、`prod`，默认 dev。可以复制 .env.example 为 .env。配置优先级从高到低为进程环境、.env、对应环境 YAML、基础 YAML。连接信息和密钥仅从环境或 .env 读取。

未设置 APP_JWT_SECRET 时业务路由公开。设置后要求密钥至少 32 字节，令牌使用 HS256 并包含有效的 exp 和非空 sub。令牌由外部服务签发，业务权限由业务模块自行处理。

```sh
APP_ENV=test APP_ADDR=127.0.0.1:9000 go run .
docker build -t local-api .
docker run --rm -e APP_ENV=prod -p 127.0.0.1:8888:8888 local-api
```

二进制运行时需能从工作目录读取 manifest/config 下的基础文件和当前环境文件，容器镜像已包含这些公开配置。脚手架来源版本见 .starter-version。

[架构与配置](docs/architecture.md) · [跨模块协作](docs/collaboration.md) · [OpenAPI](docs/openapi.yaml) · [开发约定](AGENTS.md)
