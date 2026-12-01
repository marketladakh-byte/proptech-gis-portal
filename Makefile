.PHONY: help build test lint tokens validate-contracts docker-up docker-down docker-logs dev

SHELL := /bin/bash
COMPOSE_FILE := infra/docker-compose.yml

help: ## Show available targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-22s\033[0m %s\n", $$1, $$2}'

tokens: ## Generate CSS and TS design tokens from tokens.json
	node packages/design-tokens/scripts/build-tokens.mjs

validate-contracts: ## Validate OpenAPI YAML, Redis Streams JSON, and Proto contracts
	@echo "Validating JSON contracts..."
	@jq empty contracts/events/redis-streams.json
	@jq empty packages/design-tokens/tokens.json
	@echo "Validating YAML contracts and compose config..."
	@ruby -ryaml -e "['contracts/openapi/core-api.yaml','contracts/openapi/ai-gis-api.yaml','render.yaml','pnpm-workspace.yaml'].each { |f| YAML.safe_load(File.read(f)) }; puts 'YAML syntax OK'"
	@docker compose -f $(COMPOSE_FILE) config --quiet && echo "Docker Compose config OK"

build: tokens ## Build all workspace packages and services
	@if [ -f apps/web/package.json ]; then pnpm --filter web build; fi
	@if [ -f apps/core-api/go.mod ]; then cd apps/core-api && go build ./cmd/server/...; fi

test: ## Run tests across all services
	@if [ -f apps/core-api/go.mod ]; then cd apps/core-api && go test ./...; fi
	@if [ -f apps/ai-gis-pipeline/pyproject.toml ]; then cd apps/ai-gis-pipeline && pytest; fi
	@if [ -f apps/web/package.json ]; then pnpm --filter web test; fi

lint: ## Run linters across all services
	@if [ -f apps/core-api/go.mod ]; then cd apps/core-api && go vet ./...; fi
	@if [ -f apps/web/package.json ]; then pnpm --filter web lint; fi

docker-up: ## Start PostGIS, Redis, and Nginx containers
	docker compose -f $(COMPOSE_FILE) up -d

docker-down: ## Stop and remove local Docker containers
	docker compose -f $(COMPOSE_FILE) down

docker-logs: ## Tail logs from local Docker containers
	docker compose -f $(COMPOSE_FILE) logs -f

dev: docker-up ## Start local infra and print dev instructions
	@echo "Infrastructure is running. Start apps/core-api (:8080), apps/ai-gis-pipeline (:8000), and apps/web (:3000)."
