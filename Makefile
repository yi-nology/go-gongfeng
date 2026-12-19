# 根模块（SDK）+ cli/gongfeng（CLI 嵌套模块）双模块开发循环。
# 本地协同走 go.work；CI 与验证一律 GOWORK=off 分模块。
SDK_DIR=.
CLI_DIR=cli/gongfeng

.PHONY: check check-cli test test-cli build-cli lint lint-cli fmt tidy clean

check: test lint
check-cli: test-cli lint-cli

test:
	GOWORK=off go test ./...

test-cli:
	GOWORK=off go test -race ./cli/gongfeng/...

lint:
	GOWORK=off go vet ./...
	@if command -v golangci-lint >/dev/null 2>&1; then GOWORK=off golangci-lint run ./...; fi

lint-cli:
	cd $(CLI_DIR) && GOWORK=off golangci-lint run --config=.golangci.yml ./...

fmt:
	gofmt -w . ./cli/gongfeng

tidy:
	GOWORK=off go mod tidy
	cd $(CLI_DIR) && GOWORK=off go mod tidy

clean:
	rm -f gongfeng coverage.out
