# Go hands-on project Makefile

.PHONY: help test test-unit test-integration test-coverage clean build dev docs-build docs-generate docs-serve docs-stop docs-rebuild docs-clean

# Default target
help: ## Show this help message
	@echo "Available commands:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# Test commands
test: ## Run all tests
	@echo "Running all tests..."
	go test -v ./...

test-unit: ## Run unit tests only
	@echo "Running unit tests..."
	go test -v ./internal/...

test-integration: ## Run integration tests only
	@echo "Running integration tests..."
	go test -v ./tests/integration/...

test-short: ## Run tests in short mode (skip integration tests)
	@echo "Running tests in short mode..."
	go test -short -v ./...

test-coverage: ## Run tests with coverage report
	@echo "Running tests with coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

test-coverage-func: ## Show test coverage by function
	@echo "Running tests with function-level coverage..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

# Development commands
dev: ## Start development environment
	docker-compose -f docker-compose.dev.yml up -d

dev-logs: ## Show development environment logs
	docker-compose -f docker-compose.dev.yml logs -f

dev-stop: ## Stop development environment
	docker-compose -f docker-compose.dev.yml down

dev-restart: ## Restart development environment
	docker-compose -f docker-compose.dev.yml restart

# Health check commands
health: ## Check application health endpoints
	@echo "Checking health endpoints..."
	@curl -s http://localhost:8080/health | python3 -m json.tool || echo "Health endpoint not responding"
	@echo ""
	@curl -s http://localhost:8080/health/ready | python3 -m json.tool || echo "Ready endpoint not responding"

# Build commands
build: ## Build the application
	go build -o bin/app main.go

clean: ## Clean up generated files and containers
	rm -f coverage.out coverage.html
	rm -rf bin/
	docker-compose -f docker-compose.dev.yml down -v

# API Documentation Generation

# HTMLドキュメントを生成
docs-build:
	docker build -f Dockerfile.docs -t go-hands-on-docs .

# HTMLドキュメントをローカルに出力
docs-generate:
	@echo "Generating HTML documentation from api-doc/api-spec.yml..."
	docker build -f Dockerfile.docs -t go-hands-on-docs .
	docker create --name temp-docs-container go-hands-on-docs
	docker cp temp-docs-container:/usr/share/nginx/html/index.html ./docs.html
	docker rm temp-docs-container
	@echo "HTML documentation generated: docs.html"

# ドキュメントサーバー起動
docs-serve:
	docker-compose -f docker-compose.docs.yml up -d

# ドキュメントサーバー停止
docs-stop:
	docker-compose -f docker-compose.docs.yml down

# ドキュメント再ビルド＆サーブ
docs-rebuild:
	docker-compose -f docker-compose.docs.yml down
	docker-compose -f docker-compose.docs.yml up -d --build

# 生成されたHTMLファイルを削除
docs-clean:
	rm -f docs.html

.PHONY: docs-build docs-generate docs-serve docs-stop docs-rebuild docs-clean