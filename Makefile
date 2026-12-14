.PHONY: run test check module build dao

run:
	go run .

test:
	go test ./...

check:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }
	go mod tidy -diff
	go vet ./...
	go test ./...

module:
	go run ./scripts/newmodule "$$name"

build:
	go build -trimpath -o bin/api .

dao:
	@test -n "$$tables" || { echo '请使用 make dao tables=表名，多个表名用英文逗号分隔'; exit 2; }
	gf gen dao -p internal/data -t "$$tables"

include scripts/newproject/smoke.mk
