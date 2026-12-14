# Go API Starter

[简体中文](README.md) · **English**

<!-- starter -->
Build a Go API with Hertz and GoFrame. To create a project, choose a new Go module path and a destination directory that does not yet exist. Its parent directory must already exist.

```sh
go run ./scripts/newproject example.com/team/shop-api ../shop-api
cd ../shop-api
```

The generated project includes the module generator, the application CI workflow, and a copy of [.starter-version](.starter-version) recording the template version. The project generator, its tests, and `make smoke` stay in this repository.

When maintaining the template, update `scripts/newproject/files.txt` whenever you add or remove files that ship with new projects. Run `make check` to verify the template. Run `make smoke` to generate a temporary project, check and build it, add the `user` and `payment` modules, then repeat the checks and build.

<!-- application -->

## Run the API

Use Go 1.25.6 or later. Run these commands from the project root. PostgreSQL and Redis are optional.

```sh
make check
make run
```

In another terminal, check the service.

```sh
curl http://127.0.0.1:8888/ping
curl http://127.0.0.1:8888/ready
```

These are the only two routes registered by default. Both are public. The first checks that the process is alive. The second checks any configured external connections. The service leaves table creation and migrations to you.

## Add a module

```sh
make module name=order
make check
make build
```

Module names must start with a lowercase letter and may contain lowercase letters, digits, and underscores. The generator preserves existing directories and creates DTOs, a handler, a service, routes, and tests. The sample detail endpoint validates and echoes `publicId`. Before releasing it, implement the business logic, authorization, and error mapping, then update both OpenAPI files.

| Command | Purpose |
|---|---|
| `make check` | Check formatting and dependencies, run `go vet`, and execute tests |
| `make build` | Build `bin/api` |
| `make dao tables=orders` | Generate data access code for the specified tables with the local GoFrame CLI |
| `go test -race ./...` | Run tests with the race detector |

Without Make, use `go run ./scripts/newmodule order`, `go test ./...`, and `go run .` directly.

## Configure and deploy

Set `APP_ENV` to `dev` (default), `test`, or `prod`. You can copy `.env.example` to `.env`. In descending order of priority, settings come from process environment variables, `.env`, the environment-specific YAML file, and the base YAML file. Connection details and secrets come only from the process environment or `.env`.

**Business routes are public when `APP_JWT_SECRET` is unset.** To enable authentication, set a secret of at least 32 bytes. An external issuer must sign tokens with HS256 and provide a valid `exp` and a nonempty `sub`. Each module handles its own authorization.

```sh
APP_ENV=test APP_ADDR=127.0.0.1:9000 go run .
docker build -t local-api .
docker run --rm -e APP_ENV=prod -p 127.0.0.1:8888:8888 local-api
```

The binary reads both the base and environment-specific files from `manifest/config` relative to its working directory. The container image includes these public settings. See [.starter-version](.starter-version) for the template version.

[Architecture and configuration](docs/architecture.en.md) · [Working across modules](docs/collaboration.en.md) · [OpenAPI](docs/openapi.en.yaml) · [Development guidelines](AGENTS.en.md)
