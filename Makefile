# Apps paths
APP_PATH= ./cmd/app/main.go

# General settings
.DEFAULT_GOAL := help
COMPOSE_COMMAND = COMPOSE_PROJECT_NAME=broker-ui docker compose -f docker-compose.yaml

# No pre-install needed for these
SWAGGER    = go run github.com/swaggo/swag/cmd/swag@v1.16.3
LINTER     = go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
FORMATTER  = go run mvdan.cc/gofumpt@latest

# Run application with PostgreSQL
run:
	@set -a; . ./.env; set +a; go run $(APP_PATH)

# Start all services
up:
	$(COMPOSE_COMMAND) --env-file=.env-docker --profile=test up -d --build 

# Start only infrastructure
up-dev:
	$(COMPOSE_COMMAND) --env-file=.env up -d --build

# Stop all services
down:
	$(COMPOSE_COMMAND) --env-file=.env down --remove-orphans

test:
	@echo "Running all tests..."
	go test -race -covermode=atomic ./...

gen-swagger: 
	$(SWAGGER) fmt && $(SWAGGER) init --pdl=1 -g $(APP_PATH) -o api

lint:
	$(LINTER) run 

lint-verbose:
	$(LINTER) run -v