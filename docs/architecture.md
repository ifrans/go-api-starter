# 架构与开发约定

**简体中文** · [English](architecture.en.md)

## 目录职责

```text
main.go                       初始化并启动 HTTP 服务
common/                       请求、响应、业务异常、国际化与分页
internal/
  boot/                       读取 .env 和 YAML 配置
  infrastructure/             管理可选的 PostgreSQL 与 Redis 连接
  cmd/                        构建 Hertz 服务
  router/                     注册公共路由，组装模块服务
  middleware/                 请求日志、TraceID、异常恢复、可选 JWT
  handler/                    健康检查与就绪检查
  module/                     业务模块，按需生成
  data/dto/                   按模块组织的接口数据结构
  data/dao/                   GoFrame 数据访问代码
  data/model/do/              数据操作对象
  data/model/entity/          数据库实体
  pkg/                        应用内共享能力
manifest/config/              可公开的默认配置
manifest/sql/migrations/      业务项目自行维护的数据库迁移
scripts/newmodule/            业务模块生成器
```

## 路由和业务模块

启动时依次加载环境变量和配置、打开已配置的外部连接、注册路由。退出时关闭连接。默认只有 `GET /ping` 和 `GET /ready`。业务路由统一挂载在 `/api/v1`，开启 JWT 后，鉴权中间件将令牌 sub 作为字符串写入 Hertz 上下文 uid。

执行 `make module name=模块名` 后，生成器创建以下内容。

- `internal/data/dto/<模块名>` 定义请求和响应结构。
- `internal/module/<模块名>/handler` 解析请求、校验输入、映射错误。
- `internal/module/<模块名>/service` 定义业务接口和实现，接收 context.Context。
- `internal/module/<模块名>/router` 注册接口，并通过全局路由进行测试。

生成器在 internal/router/modules.go 中组装依赖。保留文件中的两处注册标记。需要调用其他业务能力时，参考[跨模块协作约定](collaboration.md)。

## 接口约定

- 业务请求用 `request.BindPlayload[T]` 解析，req 必须存在且非 null。语言按正文 lang、X-Lang、Accept-Language、中文的顺序选择。
- JSON 字段使用 camelCase。公开标识使用 publicId，数据库关系可使用内部数字主键。
- 响应字段为 code、message、data、timestamp 和 traceID。时间使用 Unix 秒，请求标识与响应头 X-Trace-ID 一致。
- 分页先调用 `pagination.Request.Normalize`。页码和每页条数缺省或为 0 时分别取 1 和 20。最大页码 1000000，每页最多 100 条。
- 新增业务码时同步维护 common/code、common/i18n 和相关测试。接口变化需同步更新[中文 OpenAPI](openapi.yaml) 和[英文 OpenAPI](openapi.en.yaml)。

| HTTP | code | 含义 |
|---|---|---|
| 200 | 0、1003 | 成功、参数错误 |
| 401 | 1401 | 令牌缺失或无效 |
| 404、405 | 1404、1405 | 路由不存在、请求方法不支持 |
| 500、503 | 1500、1503 | 服务异常、外部连接不可用 |
| 504 | 1504 | 请求超过截止时间 |

## 配置和运行

`APP_ENV` 只接受 dev、test、prod，缺省为 dev。进程环境变量覆盖 .env，两者再覆盖 manifest/config/config.<环境>.yaml 和 config.yaml。环境文件只需提供变化字段，当前环境文件和基础文件都必须存在。YAML 使用严格字段校验。新增配置时同步调整 internal/boot/config、配置文件和 .env.example。

| 配置 | 用途和默认约定 |
|---|---|
| APP_ADDR | 监听地址，默认 127.0.0.1:8888 |
| APP_LOG_FORMAT、APP_LOG_LEVEL | text 或 json，开发 debug、测试 warn、生产 info 和 JSON |
| APP_REQUEST_TIMEOUT | 请求处理时间，默认 10s |
| APP_READ_TIMEOUT、APP_WRITE_TIMEOUT | 连接读写超时，默认 15s 和 20s，写超时需要大于请求超时 |
| APP_SHUTDOWN_TIMEOUT | 收到 SIGINT、SIGTERM、SIGHUP 后等待在途请求，默认 15s |
| APP_PG_LINK | PostgreSQL 连接串，未配置时不打开数据库 |
| APP_PG_MAX_OPEN、APP_PG_MAX_IDLE | 连接池最大打开数和空闲数，基础值为 20、5 |
| APP_PG_MAX_LIFETIME、APP_PG_MAX_IDLE_TIME | 连接最大存活时间 30m，空闲回收时间 5m |
| APP_REDIS_ADDR、APP_REDIS_PASSWORD | 可选的 Redis 地址和密码 |
| APP_REDIS_POOL_SIZE、APP_REDIS_MAX_IDLE | Redis 连接池大小和最大空闲数，基础值为 20、5 |
| APP_REDIS_TIMEOUT | Redis 连接、读写及池等待超时，默认 2s |
| APP_CACHE_PREFIX、APP_CACHE_TTL | 应用键前缀与默认过期时间，默认 api 和 5m |

### 请求和错误

请求中间件为下游提供带截止时间的 context。数据库查询、外部 HTTP、队列等待及耗时计算要尊重 ctx.Done()。超时后中间件在 Handler 返回时将缓冲响应替换为 HTTP 504。它不会强制停止忽略 context 的操作，也不会撤销已经提交的写入。流式响应需要独立的超时策略。

Service 用 `errcode.New(code.InvalidPayload)` 表达业务错误，或用 `errcode.Wrap(code.Unavailable, err)` 保留原始原因。Handler 把错误交给 `response.FailErr(ctx, c, err)`。支持 errors.Is 和 errors.As。未登记的错误和未知业务码统一返回 500，不向调用方输出原始错误。模块生成器保留原有的通用错误处理，接入具体业务时再应用上述映射。

访问日志使用 slog，输出到标准输出。字段包括 env、traceID、method、route、status 和 elapsed_ms。仅记录路由模板，不记录查询参数、请求正文或认证头。Hertz 自身诊断日志由框架输出。

### 基础设施与依赖注入

启动时初始化连接并检查可用性，连接失败时停止启动。全局路由将 resources 传到 registerModules。业务服务通过构造函数接收所需的 resources.DB、resources.Cache 或更小的查询接口。未启用的外部资源为 nil。需要强制依赖某项服务时，在启动阶段明确检查该配置。关闭时先等待 HTTP 停机，再释放连接。

PostgreSQL 使用 GoFrame 默认数据库组，以便生成的 DAO 和显式传入的 DB 共享连接池。服务内避免重复取全局实例。CLI 使用独立的本地配置，可在 Git 忽略的 hack/config.yaml 配置连接。用 `make dao tables=表名` 生成数据访问代码，多个表名用英文逗号分隔。事务内传递回调 ctx，勿手改 dao/internal、model/do 和 model/entity。

Redis 缓存键采用 `应用前缀:环境:业务域:标识`。共享 Redis 时为每个项目设置唯一的 APP_CACHE_PREFIX。通过 Cache.Set 写 JSON，ttl 为 0 使用默认值，最短 1ms。Cache.Get 将 JSON 解码到目标指针，未命中返回 false 和 nil，连接及解码错误单独处理。Cache.Delete 按业务域和标识删除。写操作应在事务提交后再使相关缓存失效。

### 测试

普通测试无需外部服务。设置 TEST_PG_LINK 和 TEST_REDIS_ADDR 后运行 `go test -count=1 ./internal/infrastructure` 可检查连接池及缓存读写、隔离、过期。使用独立测试服务，Redis 测试采用短期随机键。独立 GitHub 仓库的工作流执行检查和构建。多项目仓库由根目录工作流进入项目目录运行相同命令。
