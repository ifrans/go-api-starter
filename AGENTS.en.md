# Go API development guidelines

[简体中文](AGENTS.md) · **English**

- Run commands from the project root. Check the module path in `go.mod` and the conventions in adjacent packages first.
- Use `make module name=order` to add a module. Preserve both registration markers in `internal/router/modules.go`. Routers group and connect routes, handlers handle HTTP, and services implement business logic.
- Wire dependencies in `internal/router/modules.go`. Pass each constructor only the connections or small interfaces it needs. Callers define cross-module query interfaces. Basic queries must avoid calling back into higher-level services. See [Working across modules](docs/collaboration.en.md).
- Put DTOs in `internal/data/dto/<module>`. Use camelCase for JSON fields and `publicId` for public identifiers. Use `request.BindPlayload`, `response.Success`, and `response.FailErr`.
- Update `common/code`, `common/i18n`, and tests together when adding business codes. Use `errcode.New` or `errcode.Wrap` in services. Keep internal errors, request bodies, full connection strings, and credentials out of responses and logs.
- Pass the request context through the call chain. Respect cancellation and deadlines in database, cache, and external calls. Scope cache keys by business domain and set an expiration on writes.
- Record database changes in `manifest/sql/migrations`. Generate DAO, DO, and Entity files with the GoFrame CLI. Leave generated code untouched.
- Put public defaults in `manifest/config`. Supply secrets and credentials through the environment and keep them out of version control.
- Update [Chinese OpenAPI](docs/openapi.yaml) and [English OpenAPI](docs/openapi.en.yaml) together when changing endpoints. Cover success, failure, and cancellation in tests. Run `make check` and, for concurrency changes, `go test -race ./...`.
