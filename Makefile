.PHONY: dev dev-down test test-backend test-frontend lint build migrate seed deploy pull-images help

# ============================================================
# Mango Prep Makefile
# ============================================================

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ---- Development ----

dev: ## Start all services for local development
	docker compose -f docker-compose.yml -f docker-compose.dev.yml up --build

dev-down: ## Stop all development services
	docker compose -f docker-compose.yml -f docker-compose.dev.yml down

dev-db: ## Start only the database
	docker compose up -d postgres

# ---- Testing ----

test: test-backend test-frontend ## Run all tests

test-backend: ## Run Go backend tests
	go test -v -race -count=1 ./...

test-frontend: ## Run frontend tests
	cd web && npm test -- --run

# ---- Linting ----

lint: ## Run all linters
	golangci-lint run ./...
	cd web && npm run lint

fmt: ## Format all code
	gofmt -w .
	cd web && npm run format

# ---- Building ----

build: ## Build production Docker images
	docker compose build

build-api: ## Build API binary
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/api ./cmd/api

build-worker: ## Build worker binary
	CGO_ENABLED=0 go build -ldflags="-s -w" -o bin/worker ./cmd/worker

# ---- Database ----

migrate: ## Run database migrations
	goose -dir migrations postgres "$(DATABASE_URL)" up

migrate-down: ## Rollback last migration
	goose -dir migrations postgres "$(DATABASE_URL)" down

migrate-status: ## Show migration status
	goose -dir migrations postgres "$(DATABASE_URL)" status

seed: ## Seed the database with sample problems
	go run scripts/seed/main.go

# ---- Deployment ----

deploy: deploy-api deploy-worker ## Deploy API and worker to Fly.io

deploy-api: ## Deploy API to Fly.io
	fly deploy -c fly.toml

deploy-worker: ## Deploy worker to Fly.io
	fly deploy -c fly.worker.toml

# ---- Sandbox ----

pull-images: ## Pre-pull language runtime images
	docker pull python:3.12-alpine
	docker pull node:20-alpine
	docker pull golang:1.22-alpine
	docker pull gcc:13
	docker pull eclipse-temurin:21-alpine
