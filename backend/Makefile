# golangci-lint のバージョン
GOLANGCI_LINT_VERSION := v2.15.0
GOLANGCI_LINT := bin/golangci-lint-$(GOLANGCI_LINT_VERSION)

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

# コミット前・PR 前に通すべきチェック一式（CI と同じ内容）
.PHONY: check
check: lint test

# 指定バージョンの golangci-lint が bin/ になければ、公式のインストールスクリプトで取得する
$(GOLANGCI_LINT):
	curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b bin $(GOLANGCI_LINT_VERSION)
	mv bin/golangci-lint $@
