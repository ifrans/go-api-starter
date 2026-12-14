# Go API 开发约定

**简体中文** · [English](AGENTS.en.md)

- 从项目根目录执行命令。先确认 go.mod 中的模块路径和相邻包的写法。
- 新增模块使用 `make module name=模块名`。保留 internal/router/modules.go 中的两处注册标记。路由只负责分组和接线，Handler 负责 HTTP，Service 负责业务。
- 在 internal/router/modules.go 组装依赖。给每个构造函数传入所需连接或小接口。跨模块查询由调用方定义接口，基础查询不回调上层服务。参考 docs/collaboration.md。
- DTO 位于 internal/data/dto/<模块名>。JSON 用 camelCase，公开标识用 publicId。使用 request.BindPlayload、response.Success 和 response.FailErr。
- 新业务码同步维护 common/code、common/i18n 和测试。服务使用 errcode.New 或 errcode.Wrap。响应和日志避免暴露内部异常、请求正文、完整连接串及凭据。
- 沿调用链传递请求 context，数据库、缓存和外部调用均应尊重取消与截止时间。缓存按业务域划分，写入设置过期时间。
- 数据库变更记录在 manifest/sql/migrations。使用 GoFrame CLI 生成 DAO、DO 和 Entity，避免手改生成代码。
- 公共默认值放在 manifest/config。密钥与连接凭据通过环境注入，不写入版本库。
- 修改接口时同步更新[中文 OpenAPI](docs/openapi.yaml) 和[英文 OpenAPI](docs/openapi.en.yaml)。为改动补充正常、失败和取消场景测试。使用 `make check` 验证，涉及并发改动时运行 `go test -race ./...`。
