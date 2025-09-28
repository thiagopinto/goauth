. PHONY: run build test clean lint help deps swagger-gen test-coverage docker-dev docker-prod docker-down docker-logs docker-clean

# Variables
BINARY_NAME=auth-server
MAIN_PATH=./cmd/server
BUILD_DIR=./bin

# Variáveis Docker
DOCKER_DEV = docker-compose -f devops/development/docker-compose.yml
DOCKER_PROD = docker-compose -f devops/production/docker-compose.yml

help:
	@echo "Makefile commands:"
	@echo "  run      - Run the application"
	@echo "  build    - Build the application"
	@echo "  test     - Run tests"
	@echo "  clean    - Clean build artifacts"
	@echo "  lint     - Run linter"

run:
	go run $(MAIN_PATH)/main.go

build:
	mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)/main.go
	@echo "Built $(BINARY_NAME) in $(BUILD_DIR)/"

test:
	go test -v ./...

test-coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint:
	golangci-lint run

seed: ## Run database seeders
	go run cmd/seed/main.go

clean:
	rm -rf $(BUILD_DIR)
	rm -f coverage.out coverage.html
	@echo "Cleaned build artifacts"
	go clean -cache

deps:
	go mod tidy
	go mod download

swagger-gen: ## Clean and regenerate Swagger documentation
	rm -rf api/docs
	swag init -generalInfo cmd/server/main.go

dev:
	air -c .air.toml

# === DESENVOLVIMENTO ===
docker-dev: ## Executar ambiente de desenvolvimento
	$(DOCKER_DEV) up --build

docker-dev-bg: ## Executar desenvolvimento em background
	$(DOCKER_DEV) up --build -d

docker-dev-down: ## Parar desenvolvimento
	$(DOCKER_DEV) down

# === PRODUÇÃO ===
docker-prod: ## Executar ambiente de produção
	$(DOCKER_PROD) up --build -d

docker-prod-down: ## Parar produção
	$(DOCKER_PROD) down

# === SERVIÇOS ESPECÍFICOS ===
docker-db: ## Executar apenas banco + Redis
	$(DOCKER_DEV) up postgres redis -d

docker-tools: ## Executar com pgAdmin + MailHog
	$(DOCKER_DEV) --profile tools up -d

# === LOGS ===
docker-logs: ## Ver logs (desenvolvimento)
	$(DOCKER_DEV) logs -f

docker-logs-api: ## Ver logs da API
	$(DOCKER_DEV) logs -f api

docker-logs-db: ## Ver logs do banco
	$(DOCKER_DEV) logs -f postgres

# === UTILITÁRIOS ===
docker-status: ## Status dos containers
	@echo "=== DESENVOLVIMENTO ==="
	@$(DOCKER_DEV) ps
	@echo "\n=== PRODUÇÃO ==="
	@$(DOCKER_PROD) ps

docker-shell: ## Shell na API (dev)
	$(DOCKER_DEV) exec api sh

docker-psql: ## PostgreSQL shell (dev)
	$(DOCKER_DEV) exec postgres psql -U myapi_user -d myapi_dev

# === LIMPEZA ===
docker-clean: ## Limpar tudo
	$(DOCKER_DEV) down -v --remove-orphans
	$(DOCKER_PROD) down -v --remove-orphans
	docker system prune -af

docker-rebuild: ## Rebuild completo
	$(DOCKER_DEV) up --build --force-recreate