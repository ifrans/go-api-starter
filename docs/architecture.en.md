# Architecture and configuration

[简体中文](architecture.md) · **English**

## Directory layout

```text
main.go                       Initialize and start the HTTP server
common/                       Requests, responses, business errors, localization, pagination
internal/
  boot/                       Load .env and YAML configuration
  infrastructure/             Manage optional PostgreSQL and Redis connections
  cmd/                        Build the Hertz server
  router/                     Register public routes and wire module services
  middleware/                 Access logs, trace IDs, panic recovery, optional JWT
  handler/                    Liveness and readiness checks
  module/                     Business modules generated on demand
  data/dto/                   Request and response types by module
  data/dao/                   GoFrame data access code
  data/model/do/              Data operation objects
  data/model/entity/          Database entities
  pkg/                        Shared application utilities
manifest/config/              Public defaults
manifest/sql/migrations/      Database migrations maintained by the application team
scripts/newmodule/            Business module generator
```

## Routes and modules

At startup the application loads environment variables and configuration, opens configured connections, and registers routes. It closes connections on shutdown. Only `GET /ping` and `GET /ready` are registered by default. Business routes live under `/api/v1`. When JWT authentication is enabled, the middleware stores the token’s `sub` as a string under `uid` in the Hertz context.

Run `make module name=order` to generate these files for the order module.

- `internal/data/dto/order` defines request and response types.
- `internal/module/order/handler` parses requests, validates input, and maps errors.
- `internal/module/order/service` defines the service interface and implementation. Service methods accept `context.Context`.
- `internal/module/order/router` registers endpoints and tests them through the application router.

The generator wires dependencies in `internal/router/modules.go`. Preserve both registration markers. See [Working across modules](collaboration.en.md) for calls into other modules.

## API conventions

- Parse business requests with `request.BindPlayload[T]`. The `req` field must be present and non-null. Language selection uses the body’s `lang`, then `X-Lang`, then `Accept-Language`, and finally Chinese.
- Use camelCase for JSON fields and `publicId` for public identifiers. Database relations can use internal numeric keys.
- Responses contain `code`, `message`, `data`, `timestamp` in Unix seconds, and `traceID` matching the `X-Trace-ID` header.
- Call `pagination.Request.Normalize` before pagination. Missing or zero values default to page 1 and 20 items per page. The maximum page number is 1,000,000 and the maximum page size is 100.
- Update `common/code`, `common/i18n`, and tests together when adding business codes. Keep the [English](openapi.en.yaml) and [Chinese](openapi.yaml) OpenAPI descriptions in sync with endpoint changes.

| HTTP | Code | Meaning |
|---|---|---|
| 200 | 0, 1003 | Success, invalid input |
| 401 | 1401 | Missing or invalid token |
| 404, 405 | 1404, 1405 | Route missing, method unsupported |
| 500, 503 | 1500, 1503 | Internal error, dependency unavailable |
| 504 | 1504 | Request deadline exceeded |

## Configuration and operation

`APP_ENV` accepts `dev` (default), `test`, or `prod`. Process environment variables take precedence over `.env`, followed by `manifest/config/config.<env>.yaml` and then `manifest/config/config.yaml`. Both YAML files must exist. The environment file only needs overrides. Unknown YAML fields cause an error. When adding settings, update `internal/boot/config`, the configuration files, and `.env.example` together.

| Setting | Purpose and defaults |
|---|---|
| APP_ADDR | Listen address, 127.0.0.1:8888 |
| APP_LOG_FORMAT, APP_LOG_LEVEL | text or json, debug in development, warn in tests, info and JSON in production |
| APP_REQUEST_TIMEOUT | Request processing limit, 10s |
| APP_READ_TIMEOUT, APP_WRITE_TIMEOUT | Read and write limits, 15s and 20s. The write limit must exceed the request limit. |
| APP_SHUTDOWN_TIMEOUT | Wait up to 15s for active requests after SIGINT, SIGTERM, or SIGHUP |
| APP_PG_LINK | PostgreSQL connection string. Leave unset to skip database initialization. |
| APP_PG_MAX_OPEN, APP_PG_MAX_IDLE | Maximum open and idle connections, base values 20 and 5 |
| APP_PG_MAX_LIFETIME, APP_PG_MAX_IDLE_TIME | Maximum connection lifetime 30m and idle time 5m |
| APP_REDIS_ADDR, APP_REDIS_PASSWORD | Optional Redis address and password |
| APP_REDIS_POOL_SIZE, APP_REDIS_MAX_IDLE | Redis pool size and maximum idle connections, base values 20 and 5 |
| APP_REDIS_TIMEOUT | Redis connection, read, write, and pool wait timeout, 2s |
| APP_CACHE_PREFIX, APP_CACHE_TTL | Application key prefix and default expiration, api and 5m |

### Requests and errors

Middleware passes a context with a deadline to downstream code. Database queries, outbound HTTP calls, queue waits, and long computations should respect `ctx.Done()`. When a handler returns after the deadline, middleware replaces the buffered response with HTTP 504. Operations that ignore cancellation can keep running, and committed writes remain in place. Streaming responses need a separate timeout policy.

Services use `errcode.New(code.InvalidPayload)` for business errors or `errcode.Wrap(code.Unavailable, err)` to preserve the cause. Handlers pass errors to `response.FailErr(ctx, c, err)`. Callers can inspect errors with `errors.Is` and `errors.As`. Unrecognized errors and unknown business codes produce HTTP 500 without exposing the underlying error. Generated modules start with generic error handling. Add specific mappings as you implement business logic.

Access logs use `slog` and go to standard output. Fields include `env`, `traceID`, `method`, `route`, `status`, and `elapsed_ms`. The route is a template. Logs omit query parameters, request bodies, and authorization headers. Hertz emits its own diagnostic logs.

### Infrastructure and dependency injection

Startup opens and checks configured connections. A failed check stops startup. The application router passes `resources` to `registerModules`. Inject `resources.DB`, `resources.Cache`, or narrower query interfaces through service constructors. Disabled resources are nil. Check required dependencies explicitly at startup. Shutdown waits for the HTTP server before releasing connections.

PostgreSQL uses GoFrame’s default database group so generated DAOs share a connection pool with the injected DB. Reuse the injected connection in services. The CLI has separate local settings in the Git-ignored `hack/config.yaml`. Run `make dao tables=orders` to generate data access code. Separate multiple table names with commas. Pass the callback context through transactions. Leave generated files in `dao/internal`, `model/do`, and `model/entity` untouched.

Redis keys follow `prefix:environment:domain:identifier`. Give each application a unique `APP_CACHE_PREFIX` when sharing Redis. `Cache.Set` writes JSON. A zero TTL selects the default and the minimum is 1ms. `Cache.Get` decodes JSON into a destination pointer. A miss returns `false, nil`. Handle connection and decoding errors separately. `Cache.Delete` removes an entry by domain and identifier. Invalidate affected entries after the transaction commits.

### Testing

Regular tests require no external services. For integration tests, set `TEST_PG_LINK` and `TEST_REDIS_ADDR`, then run `go test -count=1 ./internal/infrastructure` to check connection pools, cache reads and writes, isolation, and expiration. Use dedicated test services. Redis tests use short-lived random keys. The standalone GitHub workflow runs checks and builds the project. In a monorepo, run the same commands from the project directory in the root workflow.
