.PHONY: smoke
# 在独立目录验证项目创建、模块注册与构建。
smoke:
	@set -eu; dir=$$(mktemp -d); trap 'rm -rf "$$dir"' EXIT; \
	export GOWORK=off; \
	go run ./scripts/newproject "example.org/smoke/api-$$$$" "$$dir/api"; \
	cd "$$dir/api"; \
	$(MAKE) check build; \
	$(MAKE) module name=user; \
	$(MAKE) module name=payment; \
	$(MAKE) check build
