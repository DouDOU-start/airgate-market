.PHONY: help install dev dev-backend dev-frontend build build-web test lint ci docker-build sync-theme

# 子 make 均在本目录运行，关闭 Entering/Leaving directory 提示。
MAKEFLAGS += --no-print-directory

GO := GOTOOLCHAIN=local go

help:
	@printf '%s\n' \
		'make install       安装 Go 与前端依赖' \
		'make dev           同时启动前后端开发服务' \
		'make build         构建内嵌前端的单二进制' \
		'make test          运行后端测试' \
		'make lint          运行格式与前端类型检查' \
		'make ci            提交前完整检查' \
		'make sync-theme    从 airgate-core 同步 theme-vars.css'

install:
	cd backend && go mod download
	cd web && pnpm install

dev:
	@echo "启动 Market 开发环境..."
	@cleanup() { \
		pids="$$(jobs -p)"; \
		if [ -n "$$pids" ]; then \
			echo "停止 Market 开发子进程..."; \
			kill $$pids 2>/dev/null || true; \
		fi; \
		wait 2>/dev/null || true; \
	}; \
	trap cleanup INT TERM EXIT; \
	$(MAKE) dev-backend & \
	$(MAKE) dev-frontend

dev-backend:
	@cd backend && \
	if command -v air > /dev/null 2>&1; then \
		air; \
	else \
		echo "未安装 air，使用普通模式启动（无热重载）"; \
		echo "安装 air: go install github.com/air-verse/air@latest"; \
		$(GO) run ./cmd/server; \
	fi

dev-frontend:
	@cd web && pnpm dev

build-web:
	cd web && pnpm build
	rm -rf backend/internal/web/webdist/*
	cp -R web/dist/. backend/internal/web/webdist/
	touch backend/internal/web/webdist/.gitkeep

build: build-web
	cd backend && go build -o market ./cmd/server

test:
	cd backend && go test ./...

lint:
	@test -z "$$(gofmt -l $$(find backend -name '*.go' -type f))" || \
		(echo 'Go 文件需要 gofmt:'; gofmt -l $$(find backend -name '*.go' -type f); exit 1)
	cd backend && go vet ./...
	cd web && pnpm type-check

ci: lint test build

docker-build:
	docker build -f deploy/Dockerfile -t airgate-market:local .

# 与 ../airgate-core 共享同一套克莱因蓝主题变量。
sync-theme:
	@src="../airgate-core/web/src/styles/theme-vars.css"; \
	dst="web/src/theme-vars.css"; \
	if [ ! -f "$$src" ]; then \
		echo "找不到 Core 主题文件: $$src"; \
		exit 1; \
	fi; \
	cp "$$src" "$$dst"; \
	echo "synced $$src -> $$dst"
