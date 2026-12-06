# golangci-lint のバージョン
GOLANGCI_LINT_VERSION := v2.15.0
GOLANGCI_LINT := bin/golangci-lint-$(GOLANGCI_LINT_VERSION)

# sqlc のバージョン
SQLC_VERSION := v1.31.1
SQLC := bin/sqlc-$(SQLC_VERSION)

# API サーバーを起動する（起動時にマイグレーションも適用される）
.PHONY: run
run:
	go run ./cmd/server

.PHONY: test
test:
	go test ./...

# 静的解析（設定は .golangci.yaml）
.PHONY: lint
lint: $(GOLANGCI_LINT)
	$(GOLANGCI_LINT) run

# フォーマットを自動修正する（gofmt / goimports）
.PHONY: fmt
fmt: $(GOLANGCI_LINT)
	$(GOLANGCI_LINT) fmt

# API 定義（../api/main.tsp）から OpenAPI（../api/openapi.yaml）と Go のサーバーコード（internal/openapi）を、
# SQL（internal/store/query）から Go の DB アクセスコード（internal/store/sqlcgen）を生成する
.PHONY: gen
gen: $(SQLC)
	pnpm --dir ../api install --frozen-lockfile
	pnpm --dir ../api run build
	go tool ogen --config .ogen.yaml --target internal/openapi --package openapi --clean ../api/openapi.yaml
	$(SQLC) generate

# コミット前・PR 前に通すべきチェック一式（CI と同じ内容）
.PHONY: check
check: lint test

# 指定バージョンの golangci-lint が bin/ になければ、公式のインストールスクリプトで取得する
$(GOLANGCI_LINT):
	curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b bin $(GOLANGCI_LINT_VERSION)
	mv bin/golangci-lint $@

# 指定バージョンの sqlc が bin/ になければ、ビルドして入れる
$(SQLC):
	CGO_ENABLED=0 GOBIN=$(CURDIR)/bin go install github.com/sqlc-dev/sqlc/cmd/sqlc@$(SQLC_VERSION)
	mv bin/sqlc $@
